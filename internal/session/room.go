// Package session owns the live state of a quiz: who is connected, which
// question is open, who answered what, and the scoreboard.
//
// Everything lives in memory (specs/16 R3). There is no database on purpose:
// restarting the process ends every game.
package session

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sort"
	"sync"
	"time"

	"quaquaquiz/internal/quiz"
)

// Status mirrors admin.State. It is duplicated to keep this package free of
// dependencies (the HTTP layer maps one to the other).
type Status string

const (
	StatusLoaded   Status = "loaded"
	StatusEnabled  Status = "enabled"
	StatusRunning  Status = "running"
	StatusFinished Status = "finished"
)

// GraceMs is how late an answer may arrive and still count (I-A2, 500 ms).
const GraceMs int64 = 500

// TickInterval is the resolution of the question timer (specs/05 §7.5).
const TickInterval = 250 * time.Millisecond

// Errors returned by Room. The HTTP/WS layer maps them to codes.
var (
	ErrNotEnabled     = errors.New("o quiz não está habilitado")
	ErrNotRunning     = errors.New("o quiz não está em andamento")
	ErrQuestionClosed = errors.New("a pergunta já foi fechada")
	ErrLate           = errors.New("resposta fora do tempo")
	ErrLocked         = errors.New("a resposta já foi travada")
	ErrNoParticipant  = errors.New("jogador não encontrado")
	ErrBanned         = errors.New("você foi removido desta partida")
	ErrInvalidChoice  = errors.New("alternativa inválida")
	ErrKicked         = errors.New("participante removido")
	ErrNoPlayers      = errors.New("ninguém conectado para iniciar")
	ErrNoQuestions    = errors.New("o quiz não tem perguntas")
	ErrAlreadyStarted = errors.New("a partida já começou")
)

// ---------------------------------------------------------------------------
// Events (specs/05 §7.4)
// ---------------------------------------------------------------------------

// Event is one frame sent to sockets.
type Event struct {
	Type string
	Data any
}

type ParticipantView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
}

type ChoiceView struct {
	Index int    `json:"index"`
	Text  string `json:"text"`
}

type LobbyData struct {
	Participants []ParticipantView `json:"participants"`
}

type QuestionData struct {
	Index   int          `json:"index"`
	Total   int          `json:"total"`
	Prompt  string       `json:"prompt"`
	Choices []ChoiceView `json:"choices"`
	EndsAt  int64        `json:"endsAt"`
}

type ProgressData struct {
	Index        int `json:"index"`
	Answered     int `json:"answered"`
	Participants int `json:"participants"`
}

type RevealData struct {
	Index   int   `json:"index"`
	Correct int   `json:"correct"`
	Counts  []int `json:"counts"`
	// Points and MyChoice are filled per recipient by the WS layer.
	Points   int `json:"points,omitempty"`
	MyChoice int `json:"myChoice"`
}

type RankRow struct {
	Rank  int    `json:"rank"`
	Name  string `json:"name"`
	Score int    `json:"score"`
	State string `json:"state"`
}

type LeaderboardData struct {
	Top []RankRow `json:"top"`
}

type FinishedData struct {
	Ranking []RankRow `json:"ranking"`
}

// AnswerResult tells the player what happened to their tap.
type AnswerResult struct {
	Choice  int
	Changed bool
	Locked  bool
}

// ---------------------------------------------------------------------------
// Room
// ---------------------------------------------------------------------------

// Participant is one player in the room.
type Participant struct {
	ID          string
	Name        string
	Seat        int // arrival order, used as the last tie breaker
	Connections int
	Banned      bool
	Removed     bool
	answers     map[int]answerRecord // question index -> answer
	score       int
	streak      int
	correct     int
	totalMs     int64 // sum of elapsed of the correct answers (tie breaker)
}

// Connected reports whether the player has at least one open socket.
func (p *Participant) Connected() bool { return p.Connections > 0 }

type answerRecord struct {
	Choice    int
	ElapsedMs int64
}

// Room is the live state of one quiz.
type Room struct {
	mu sync.Mutex

	QuizID    int
	File      string
	Name      string
	Config    quiz.Config
	Questions []quiz.Question

	status Status
	order  []int // question indices, possibly shuffled
	index  int   // position in order
	open   bool

	startedAt time.Time
	startedQ  time.Time // when the current question opened
	endsAt    time.Time
	finished  bool

	// autoNextAt is when the next question opens by itself after the partial
	// leaderboard (ADR-0105). Only meaningful while autoNextSet is true.
	autoNextSet bool
	autoNextAt  time.Time
	// onAutoFinish runs (outside the lock) when the match finishes because of
	// the automatic advance, so the caller can write the report (L-5/D-42).
	onAutoFinish func()

	participants []*Participant
	byID         map[string]*Participant
	bannedNames  map[string]bool

	listeners []func(Event)
	ticker    *time.Ticker
	stopTick  chan struct{}
	autoTick  bool
	now       func() time.Time

	// display maps the choice order shown to players -> original index.
	display []int
}

// NewRoom builds a room for a quiz. `now` defaults to time.Now.
func NewRoom(id int, file, name string, cfg quiz.Config, questions []quiz.Question) *Room {
	order := make([]int, len(questions))
	for i := range questions {
		order[i] = i
	}
	if cfg.RandomizeQuestions {
		shuffleInts(order)
	}
	r := &Room{
		QuizID:      id,
		File:        file,
		Name:        name,
		Config:      cfg,
		Questions:   questions,
		status:      StatusLoaded,
		order:       order,
		index:       -1,
		byID:        make(map[string]*Participant),
		bannedNames: make(map[string]bool),
		now:         time.Now,
		autoTick:    true,
	}
	return r
}

// OnAutoFinish registers the hook run when an automatic advance finishes the match.
func (r *Room) OnAutoFinish(fn func()) { r.mu.Lock(); r.onAutoFinish = fn; r.mu.Unlock() }

// SetClock overrides the clock (tests).
func (r *Room) SetClock(fn func() time.Time) { r.mu.Lock(); r.now = fn; r.mu.Unlock() }

// SetAutoTick disables the internal timer (tests drive Tick manually).
func (r *Room) SetAutoTick(on bool) { r.mu.Lock(); r.autoTick = on; r.mu.Unlock() }

// Status returns the current status.
func (r *Room) Status() Status { r.mu.Lock(); defer r.mu.Unlock(); return r.status }

// SetStatus is used by the admin store mirror.
func (r *Room) SetStatus(s Status) { r.mu.Lock(); r.status = s; r.mu.Unlock() }

// AddListener registers an event sink; the returned func removes it.
func (r *Room) AddListener(fn func(Event)) func() {
	r.mu.Lock()
	r.listeners = append(r.listeners, fn)
	idx := len(r.listeners) - 1
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if idx < len(r.listeners) {
			r.listeners[idx] = nil
		}
	}
}

// dispatch sends events to listeners. Called without the lock held.
func (r *Room) dispatch(events []Event) {
	if len(events) == 0 {
		return
	}
	r.mu.Lock()
	sinks := make([]func(Event), 0, len(r.listeners))
	for _, fn := range r.listeners {
		if fn != nil {
			sinks = append(sinks, fn)
		}
	}
	r.mu.Unlock()
	for _, ev := range events {
		for _, sink := range sinks {
			sink(ev)
		}
	}
}

// Join adds a player. Late joiners are accepted only when allowed; they wait
// for the next question (C-35).
func (r *Room) Join(name string) (string, []Event, error) {
	r.mu.Lock()
	if r.status != StatusEnabled && r.status != StatusRunning {
		r.mu.Unlock()
		return "", nil, ErrNotEnabled
	}
	if r.status == StatusRunning && !r.Config.AllowLateJoin {
		r.mu.Unlock()
		return "", nil, ErrAlreadyStarted
	}
	key := normalizeName(name)
	if r.bannedNames[key] {
		r.mu.Unlock()
		return "", nil, ErrBanned
	}
	id := newID()
	p := &Participant{ID: id, Name: name, Seat: len(r.participants), answers: map[int]answerRecord{}}
	r.participants = append(r.participants, p)
	r.byID[id] = p
	events := []Event{{Type: "lobby", Data: r.lobbyDataLocked()}}
	r.mu.Unlock()
	r.dispatch(events)
	return id, events, nil
}

// AttachSocket marks the participant connected and tells the room.
func (r *Room) AttachSocket(pid string) ([]Event, error) {
	r.mu.Lock()
	p, ok := r.byID[pid]
	if !ok || p.Removed {
		r.mu.Unlock()
		return nil, ErrKicked
	}
	p.Connections++
	events := []Event{{Type: "lobby", Data: r.lobbyDataLocked()}}
	r.mu.Unlock()
	r.dispatch(events)
	return events, nil
}

// DetachSocket marks a socket closed. The participant stays in the game
// (their answers and score remain, C-41).
func (r *Room) DetachSocket(pid string) []Event {
	r.mu.Lock()
	p, ok := r.byID[pid]
	if !ok {
		r.mu.Unlock()
		return nil
	}
	if p.Connections > 0 {
		p.Connections--
	}
	events := []Event{{Type: "lobby", Data: r.lobbyDataLocked()}}
	r.mu.Unlock()
	r.dispatch(events)
	return events
}

// Kick disconnects a participant (they may come back).
func (r *Room) Kick(pid string) error {
	r.mu.Lock()
	p, ok := r.byID[pid]
	if !ok {
		r.mu.Unlock()
		return ErrNoParticipant
	}
	p.Connections = 0
	p.Removed = true
	events := []Event{{Type: "lobby", Data: r.lobbyDataLocked()}}
	r.mu.Unlock()
	r.dispatch(events)
	return nil
}

// Ban disconnects and blocks the name for this quiz (V-03).
func (r *Room) Ban(pid string) error {
	r.mu.Lock()
	p, ok := r.byID[pid]
	if !ok {
		r.mu.Unlock()
		return ErrNoParticipant
	}
	p.Connections = 0
	p.Removed = true
	p.Banned = true
	r.bannedNames[normalizeName(p.Name)] = true
	events := []Event{{Type: "lobby", Data: r.lobbyDataLocked()}}
	r.mu.Unlock()
	r.dispatch(events)
	return nil
}

// Start enables the game and opens the first question.
func (r *Room) Start() ([]Event, error) {
	r.mu.Lock()
	if r.status == StatusRunning {
		r.mu.Unlock()
		return nil, ErrAlreadyStarted
	}
	if len(r.order) == 0 {
		r.mu.Unlock()
		return nil, ErrNoQuestions
	}
	if r.connectedLocked() == 0 {
		r.mu.Unlock()
		return nil, ErrNoPlayers
	}
	r.status = StatusRunning
	r.index = -1
	r.startedAt = r.now()
	events := r.openNextLocked()
	r.mu.Unlock()
	if r.autoTick {
		r.startTicker()
	}
	r.dispatch(events)
	return events, nil
}

// Answer records (or changes) a player's choice. The last choice before the
// question closes wins (D-53).
func (r *Room) Answer(pid string, choice int, at time.Time) (AnswerResult, error) {
	r.mu.Lock()
	p, ok := r.byID[pid]
	if !ok || p.Removed {
		r.mu.Unlock()
		return AnswerResult{}, ErrNoParticipant
	}
	if r.status != StatusRunning || !r.open {
		r.mu.Unlock()
		return AnswerResult{}, ErrQuestionClosed
	}
	if r.index < 0 || r.index >= len(r.order) {
		r.mu.Unlock()
		return AnswerResult{}, ErrQuestionClosed
	}
	limitMs := r.Config.QuestionTime.Milliseconds()
	elapsed := at.Sub(r.startedQ).Milliseconds()
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed > limitMs+GraceMs {
		r.mu.Unlock()
		return AnswerResult{}, ErrLate
	}
	original := r.originalChoiceLocked(choice)
	if original < 0 {
		r.mu.Unlock()
		return AnswerResult{}, ErrInvalidChoice
	}

	_, had := p.answers[r.index]
	if had && r.Config.LockOnFirstTap {
		r.mu.Unlock()
		return AnswerResult{}, ErrLocked
	}
	p.answers[r.index] = answerRecord{Choice: original, ElapsedMs: elapsed}

	res := AnswerResult{Choice: choice, Changed: had, Locked: r.Config.LockOnFirstTap}
	var events []Event
	if r.allAnsweredLocked() {
		events = r.closeQuestionLocked("todos responderam")
	}
	r.mu.Unlock()
	r.dispatch(events)
	return res, nil
}

// Tick closes the question when the time is over.
func (r *Room) Tick(at time.Time) []Event {
	r.mu.Lock()
	if r.status != StatusRunning {
		r.mu.Unlock()
		return nil
	}
	var events []Event
	switch {
	case r.open:
		if at.Before(r.endsAt) {
			r.mu.Unlock()
			return nil
		}
		events = r.closeQuestionLocked("tempo esgotado")
	case r.autoNextSet:
		if at.Before(r.autoNextAt) {
			r.mu.Unlock()
			return nil
		}
		// The partial leaderboard has been shown for leaderboardTime: go on.
		events = r.openNextLocked()
	default:
		r.mu.Unlock()
		return nil
	}
	finishedNow := r.status == StatusFinished
	onFinish := r.onAutoFinish
	r.mu.Unlock()

	// The report must exist before anyone hears "finished": clients and the
	// panel may read the result file as soon as the event arrives.
	if finishedNow && onFinish != nil {
		onFinish()
	}
	r.dispatch(events)
	return events
}

// CloseQuestion lets the admin close the current question early.
func (r *Room) CloseQuestion() ([]Event, error) {
	r.mu.Lock()
	if r.status != StatusRunning || !r.open {
		r.mu.Unlock()
		return nil, ErrQuestionClosed
	}
	events := r.closeQuestionLocked("fechada pelo apresentador")
	r.mu.Unlock()
	r.dispatch(events)
	return events, nil
}

// Next opens the next question or finishes the game.
func (r *Room) Next() ([]Event, error) {
	r.mu.Lock()
	if r.status != StatusRunning {
		r.mu.Unlock()
		return nil, ErrNotRunning
	}
	if r.open {
		r.mu.Unlock()
		return nil, ErrQuestionClosed
	}
	events := r.openNextLocked()
	r.mu.Unlock()
	r.dispatch(events)
	return events, nil
}

// Finish ends the game and returns the result snapshot.
func (r *Room) Finish(at time.Time, complete bool) (Result, []Event, error) {
	r.mu.Lock()
	if r.finished {
		// Idempotent: the second call must not write another file (D-42).
		res := r.resultLocked(at, complete)
		r.mu.Unlock()
		return res, nil, nil
	}
	if r.status != StatusRunning && r.status != StatusEnabled {
		r.mu.Unlock()
		return Result{}, nil, ErrNotRunning
	}
	r.open = false
	r.finished = true
	r.status = StatusFinished
	res := r.resultLocked(at, complete)
	events := []Event{{Type: "finished", Data: FinishedData{Ranking: res.Ranking}}}
	r.mu.Unlock()
	r.stopTicker()
	r.dispatch(events)
	return res, events, nil
}

// MatchFinished reports whether a match was already played in this room, so the
// next one can start from a clean state (D-41).
func (r *Room) MatchFinished() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.finished
}

// Reopen resets the room so the quiz can run again (C-26).
func (r *Room) Reopen() {
	r.mu.Lock()
	r.status = StatusEnabled
	r.finished = false
	r.open = false
	r.index = -1
	r.startedAt = time.Time{}
	r.endsAt = time.Time{}
	for _, p := range r.participants {
		delete(r.byID, p.ID)
	}
	r.participants = nil
	r.bannedNames = map[string]bool{}
	r.mu.Unlock()
}

// ---------------------------------------------------------------------------
// Views
// ---------------------------------------------------------------------------

// CurrentQuestion returns the question currently open (or the next to open).
func (r *Room) CurrentQuestion() (QuestionData, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.index < 0 || r.index >= len(r.order) || !r.open {
		return QuestionData{}, false
	}
	return r.questionDataLocked(), true
}

// participants returns a copy of the slices used by the views.
func (r *Room) Participants() []ParticipantView {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lobbyDataLocked().Participants
}

// Ranking returns the scoreboard ordered by score, then fastest, then arrival.
func (r *Room) Ranking() []RankRow {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rankingLocked()
}

// Participant returns a snapshot of one player.
func (r *Room) Participant(pid string) (ParticipantView, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.byID[pid]
	if !ok {
		return ParticipantView{}, false
	}
	return ParticipantView{ID: p.ID, Name: p.Name, Connected: p.Connected()}, true
}

// Profile is what the socket sends to the player after hello.
type Profile struct {
	ParticipantID string `json:"participantId"`
	Name          string `json:"name"`
	Score         int    `json:"score"`
	Streak        int    `json:"streak"`
	Answered      bool   `json:"answeredCurrent"`
}

// Profile returns the personal state for the hello frame.
func (r *Room) Profile(pid string) (Profile, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.byID[pid]
	if !ok {
		return Profile{}, false
	}
	_, answered := p.answers[r.index]
	return Profile{
		ParticipantID: p.ID,
		Name:          p.Name,
		Score:         p.score,
		Streak:        p.streak,
		Answered:      answered,
	}, true
}

// PersonalOutcome is what a reveal shows to one player: the choice they made
// (in the order they saw it) and the points that question earned them.
func (r *Room) PersonalOutcome(pid string) (myChoice, points int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.byID[pid]
	if !ok {
		return -1, 0
	}
	rec, ok := p.answers[r.index]
	if !ok {
		return -1, 0
	}
	// Points are derived from the cumulative recompute so streaks stay right.
	before := 0
	total := 0
	for i := 0; i <= r.index && i < len(r.order); i++ {
		answer, has := p.answers[i]
		if !has {
			before = 0
			continue
		}
		q := r.Questions[r.order[i]]
		res := ComputeScore(ScoreInput{
			IsCorrect:     answer.Choice == q.Correct,
			BasePoints:    BasePoints,
			ElapsedMs:     answer.ElapsedMs,
			TimeLimitMs:   r.Config.QuestionTime.Milliseconds(),
			CurrentStreak: before,
			SpeedScoring:  r.Config.SpeedScoring,
		})
		before = res.StreakAfter
		if i == r.index {
			total = res.Points
		}
	}
	// Convert the stored original index back to the index this player saw.
	shown := -1
	for idx, orig := range r.display {
		if orig == rec.Choice {
			shown = idx
			break
		}
	}
	return shown, total
}

// RevealData returns the last closed question with counts (empty when none).
// After the final question r.index points one past the deck, so there is
// nothing to reveal and the caller must get ok=false instead of a panic.
func (r *Room) RevealData() (RevealData, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.revealLocked()
}

// Snapshot is the state sent on hello/reconnect.
type Snapshot struct {
	QuizID   int           `json:"quizId"`
	Name     string        `json:"name"`
	Status   Status        `json:"status"`
	Index    int           `json:"index"`
	Total    int           `json:"total"`
	EndsAtMs int64         `json:"endsAt,omitempty"`
	Question *QuestionData `json:"question,omitempty"`
}

// Snapshot builds the reconnect state for a player.
func (r *Room) Snapshot(_ string) Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := Snapshot{
		QuizID: r.QuizID,
		Name:   r.Name,
		Status: r.status,
		Index:  r.index,
		Total:  len(r.order),
	}
	if r.open {
		q := r.questionDataLocked()
		s.Question = &q
		s.EndsAtMs = q.EndsAt
	}
	return s
}

// ---------------------------------------------------------------------------
// Internals (call with the lock held)
// ---------------------------------------------------------------------------

func (r *Room) questionDataLocked() QuestionData {
	q := r.Questions[r.order[r.index]]
	out := make([]ChoiceView, 0, len(q.Choices))
	for shown, orig := range r.display {
		if orig >= 0 && orig < len(q.Choices) {
			out = append(out, ChoiceView{Index: shown, Text: q.Choices[orig]})
		}
	}
	return QuestionData{
		Index:   r.index,
		Total:   len(r.order),
		Prompt:  q.Prompt,
		Choices: out,
		EndsAt:  r.endsAt.UnixMilli(),
	}
}

// shuffledOrder builds the display order for one question. The answer key stays
// in the original index (S-02), so the mapping is kept server side only.
func shuffledOrder(n int, shuffle bool) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	if shuffle {
		shuffleInts(order)
	}
	return order
}

// originalChoice converts the index the player tapped into the quiz index.
func (r *Room) originalChoiceLocked(shown int) int {
	if len(r.display) == 0 {
		return shown
	}
	if shown < 0 || shown >= len(r.display) {
		return -1
	}
	return r.display[shown]
}

func (r *Room) lobbyDataLocked() LobbyData {
	out := make([]ParticipantView, 0, len(r.participants))
	for _, p := range r.participants {
		if p.Removed {
			continue
		}
		out = append(out, ParticipantView{ID: p.ID, Name: p.Name, Connected: p.Connected()})
	}
	return LobbyData{Participants: out}
}

func (r *Room) connectedLocked() int {
	n := 0
	for _, p := range r.participants {
		if p.Connected() && !p.Removed {
			n++
		}
	}
	return n
}

func (r *Room) allAnsweredLocked() bool {
	connected := 0
	answered := 0
	for _, p := range r.participants {
		if p.Removed || !p.Connected() {
			continue
		}
		connected++
		if _, ok := p.answers[r.index]; ok {
			answered++
		}
	}
	return connected > 0 && answered == connected
}

func (r *Room) openNextLocked() []Event {
	// Opening a question (by hand or by the timer) always cancels a pending advance.
	r.autoNextSet = false
	r.index++
	if r.index >= len(r.order) {
		r.open = false
		r.status = StatusFinished
		r.finished = true
		res := r.resultLocked(r.now(), true)
		return []Event{{Type: "finished", Data: FinishedData{Ranking: res.Ranking}}}
	}
	r.open = true
	r.startedQ = r.now()
	r.endsAt = r.startedQ.Add(r.Config.QuestionTime)
	r.display = shuffledOrder(len(r.Questions[r.order[r.index]].Choices), r.Config.RandomizeChoices)
	q := r.questionDataLocked()
	return []Event{{Type: "question", Data: q}}
}

func (r *Room) closeQuestionLocked(reason string) []Event {
	if !r.open {
		return nil
	}
	r.open = false
	r.recomputeScoresLocked()

	reveal, ok := r.revealLocked()
	if !ok {
		return nil
	}
	events := []Event{{Type: "reveal", Data: reveal}}
	if r.Config.ShowLeaderboard {
		events = append(events, Event{Type: "leaderboard", Data: LeaderboardData{Top: topN(r.rankingLocked(), 5)}})
		if r.Config.LeaderboardTime > 0 {
			r.autoNextSet = true
			r.autoNextAt = r.now().Add(r.Config.LeaderboardTime)
		}
	}
	return events
}

func (r *Room) revealLocked() (RevealData, bool) {
	if r.index < 0 || r.index >= len(r.order) {
		return RevealData{}, false
	}
	q := r.Questions[r.order[r.index]]
	// Counts are collected by original index, then re-expressed in the order the
	// players saw the choices (the client only knows that order).
	byOriginal := make([]int, len(q.Choices))
	for _, p := range r.participants {
		if rec, ok := p.answers[r.index]; ok && rec.Choice >= 0 && rec.Choice < len(byOriginal) {
			byOriginal[rec.Choice]++
		}
	}
	counts := make([]int, len(r.display))
	correct := -1
	for shown, orig := range r.display {
		if orig >= 0 && orig < len(byOriginal) {
			counts[shown] = byOriginal[orig]
		}
		if orig == q.Correct {
			correct = shown
		}
	}
	if correct < 0 {
		correct = 0
	}
	return RevealData{Index: r.index, Correct: correct, Counts: counts}, true
}

// recomputeScoresLocked recalculates every score from the stored answers, in
// question order. Doing it this way makes the result independent of the order
// in which answers arrived (SC-8) and of answer changes.
func (r *Room) recomputeScoresLocked() {
	for _, p := range r.participants {
		p.score = 0
		p.streak = 0
		p.correct = 0
		p.totalMs = 0
		// Scores are keyed by position in the shuffled order, so a player who
		// joined late simply has no record for the earlier positions.
		for i := 0; i < len(r.order); i++ {
			rec, ok := p.answers[i]
			if !ok {
				p.streak = 0
				continue
			}
			q := r.Questions[r.order[i]]
			isCorrect := rec.Choice == q.Correct
			res := ComputeScore(ScoreInput{
				IsCorrect:     isCorrect,
				BasePoints:    BasePoints,
				ElapsedMs:     rec.ElapsedMs,
				TimeLimitMs:   r.Config.QuestionTime.Milliseconds(),
				CurrentStreak: p.streak,
				SpeedScoring:  r.Config.SpeedScoring,
			})
			p.score += res.Points
			p.streak = res.StreakAfter
			if isCorrect {
				p.correct++
				p.totalMs += rec.ElapsedMs
			}
		}
	}
}

func (r *Room) rankingLocked() []RankRow {
	// Everyone who joined appears (C-41), including kicked/banned/disconnected.
	players := make([]*Participant, 0, len(r.participants))
	players = append(players, r.participants...)
	sort.SliceStable(players, func(i, j int) bool {
		a, b := players[i], players[j]
		if a.score != b.score {
			return a.score > b.score
		}
		if a.totalMs != b.totalMs {
			return a.totalMs < b.totalMs
		}
		return a.Seat < b.Seat
	})
	out := make([]RankRow, 0, len(players))
	for i, p := range players {
		out = append(out, RankRow{Rank: i + 1, Name: p.Name, Score: p.score, State: stateLabel(p)})
	}
	return out
}

func stateLabel(p *Participant) string {
	switch {
	case p.Banned:
		return "removido"
	case p.Removed:
		return "removido"
	case p.Connected():
		return "conectado"
	default:
		return "desconectado"
	}
}

func topN(rows []RankRow, n int) []RankRow {
	if len(rows) <= n {
		return rows
	}
	return rows[:n]
}

// Result is everything needed to write the .md file (specs/19 §3.1).
type Result struct {
	QuizID       int
	QuizName     string
	File         string
	Config       quiz.Config
	StartedAt    time.Time
	EndedAt      time.Time
	Complete     bool
	Total        int
	Played       int
	Ranking      []RankRow
	Participants []ParticipantResult
	Questions    []QuestionResult
}

// ParticipantResult carries the per-player numbers for the report.
type ParticipantResult struct {
	Name    string
	Score   int
	Correct int
	TotalMs int64
	State   string
	Rank    int
}

// QuestionResult carries the per-question numbers for the report.
type QuestionResult struct {
	Prompt       string
	Choices      []string
	Correct      int
	Counts       []int
	Answered     int
	AvgMs        int64
	Participants int
}

func (r *Room) resultLocked(at time.Time, complete bool) Result {
	r.recomputeScoresLocked()
	ranking := r.rankingLocked()

	parts := make([]ParticipantResult, 0, len(r.participants))
	rankByName := map[string]int{}
	for _, row := range ranking {
		rankByName[row.Name] = row.Rank
	}
	for _, p := range r.participants {
		parts = append(parts, ParticipantResult{
			Name:    p.Name,
			Score:   p.score,
			Correct: p.correct,
			TotalMs: p.totalMs,
			State:   stateLabel(p),
			Rank:    rankByName[p.Name],
		})
	}

	played := 0
	for i := 0; i < len(r.order); i++ {
		if i > r.index {
			break
		}
		played++
	}

	questions := make([]QuestionResult, 0, played)
	for i := 0; i < played; i++ {
		q := r.Questions[r.order[i]]
		counts := make([]int, len(q.Choices))
		answered := 0
		var sumMs int64
		for _, p := range r.participants {
			rec, ok := p.answers[i]
			if !ok {
				continue
			}
			answered++
			sumMs += rec.ElapsedMs
			if rec.Choice >= 0 && rec.Choice < len(counts) {
				counts[rec.Choice]++
			}
		}
		var avg int64
		if answered > 0 {
			avg = sumMs / int64(answered)
		}
		questions = append(questions, QuestionResult{
			Prompt:       q.Prompt,
			Choices:      append([]string(nil), q.Choices...),
			Correct:      q.Correct,
			Counts:       counts,
			Answered:     answered,
			AvgMs:        avg,
			Participants: len(parts),
		})
	}

	return Result{
		QuizID:       r.QuizID,
		QuizName:     r.Name,
		File:         r.File,
		Config:       r.Config,
		StartedAt:    r.startedAt,
		EndedAt:      at,
		Complete:     complete && r.index >= len(r.order)-1,
		Total:        len(r.order),
		Played:       played,
		Ranking:      ranking,
		Participants: parts,
		Questions:    questions,
	}
}

func (r *Room) startTicker() {
	r.mu.Lock()
	if r.ticker != nil {
		r.mu.Unlock()
		return
	}
	r.ticker = time.NewTicker(TickInterval)
	r.stopTick = make(chan struct{})
	ticker := r.ticker
	stop := r.stopTick
	r.mu.Unlock()

	go func() {
		for {
			select {
			case t := <-ticker.C:
				r.Tick(t)
			case <-stop:
				return
			}
		}
	}()
}

func (r *Room) stopTicker() {
	r.mu.Lock()
	ticker := r.ticker
	stop := r.stopTick
	r.ticker = nil
	r.stopTick = nil
	r.mu.Unlock()
	if ticker != nil {
		ticker.Stop()
	}
	if stop != nil {
		close(stop)
	}
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func normalizeName(name string) string {
	out := make([]rune, 0, len(name))
	prevSpace := false
	for _, r := range name {
		if r == ' ' || r == '\t' || r == '\n' {
			if !prevSpace && len(out) > 0 {
				out = append(out, ' ')
			}
			prevSpace = true
			continue
		}
		prevSpace = false
		out = append(out, r)
	}
	for len(out) > 0 && out[len(out)-1] == ' ' {
		out = out[:len(out)-1]
	}
	return toLower(string(out))
}

func toLower(s string) string {
	out := []rune(s)
	for i, r := range out {
		if r >= 'A' && r <= 'Z' {
			out[i] = r + ('a' - 'A')
		}
	}
	return string(out)
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	s := hex.EncodeToString(b[:])
	return s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:32]
}

func shuffleInts(v []int) {
	n := len(v)
	if n < 2 {
		return
	}
	for i := n - 1; i > 0; i-- {
		j := randInt(i + 1)
		v[i], v[j] = v[j], v[i]
	}
}

func randInt(n int) int {
	if n <= 1 {
		return 0
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	var v uint64
	for _, c := range b {
		v = v<<8 | uint64(c)
	}
	return int(v % uint64(n))
}
