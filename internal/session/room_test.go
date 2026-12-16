package session

import (
	"errors"
	"testing"
	"time"

	"quaquaquiz/internal/quiz"
)

func testQuiz() (*quiz.Quiz, []quiz.Question) {
	cfg := quiz.DefaultConfig()
	cfg.QuestionTime = 10 * time.Second
	cfg.RandomizeChoices = false
	questions := []quiz.Question{
		{Prompt: "Q1 française", Correct: 0, Choices: []string{"Paris", "Londres", "Berlim"}},
		{Prompt: "Q2 brasil", Correct: 1, Choices: []string{"Rio", "Brasília", "Recife"}},
	}
	return &quiz.Quiz{Name: "Teste", Config: cfg, Questions: questions}, questions
}

type fixture struct {
	room   *Room
	events []Event
	clock  time.Time
}

func newFixture(t *testing.T, mutate func(*quiz.Config)) *fixture {
	t.Helper()
	q, questions := testQuiz()
	if mutate != nil {
		mutate(&q.Config)
	}
	r := NewRoom(4821, "teste.qqq.yaml", q.Name, q.Config, questions)
	r.SetAutoTick(false)
	f := &fixture{room: r, clock: time.Unix(1_700_000_000, 0)}
	r.SetClock(func() time.Time { return f.clock })
	r.AddListener(func(ev Event) { f.events = append(f.events, ev) })
	r.SetStatus(StatusEnabled)
	return f
}

func (f *fixture) advance(d time.Duration) { f.clock = f.clock.Add(d) }

// connect joins a player and opens a socket.
func (f *fixture) connect(t *testing.T, name string) string {
	t.Helper()
	pid, _, err := f.room.Join(name)
	if err != nil {
		t.Fatalf("join %s falhou: %v", name, err)
	}
	if _, err := f.room.AttachSocket(pid); err != nil {
		t.Fatalf("attach %s falhou: %v", name, err)
	}
	return pid
}

func TestStart_RequiresPlayers(t *testing.T) {
	f := newFixture(t, nil)
	if _, err := f.room.Start(); !errors.Is(err, ErrNoPlayers) {
		t.Fatalf("esperava ErrNoPlayers, veio %v", err)
	}
}

func TestStart_OpensFirstQuestion(t *testing.T) {
	f := newFixture(t, nil)
	f.connect(t, "Ana")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	if f.room.Status() != StatusRunning {
		t.Fatalf("status deveria ser running, veio %s", f.room.Status())
	}

	var question *QuestionData
	for _, ev := range f.events {
		if ev.Type == "question" {
			data := ev.Data.(QuestionData)
			question = &data
		}
	}
	if question == nil {
		t.Fatal("esperava evento question")
	}
	if question.Index != 0 || question.Total != 2 {
		t.Fatalf("índice/total errados: %+v", question)
	}
	if len(question.Choices) != 3 {
		t.Fatalf("esperava 3 alternativas, veio %d", len(question.Choices))
	}
	// The prompt must not leak the answer.
	if question.Choices[0].Text != "Paris" {
		t.Fatalf("alternativa inesperada: %+v", question.Choices[0])
	}
}

func TestTGAME1_ChangingAnswerUsesLastChoice(t *testing.T) {
	f := newFixture(t, nil)
	ana := f.connect(t, "Ana")
	f.connect(t, "Bruno")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}

	if _, err := f.room.Answer(ana, 2, f.clock); err != nil { // wrong: Berlim
		t.Fatalf("primeira resposta falhou: %v", err)
	}
	f.advance(2 * time.Second)
	if res, err := f.room.Answer(ana, 0, f.clock); err != nil { // right: Paris
		t.Fatalf("troca de resposta falhou: %v", err)
	} else if !res.Changed {
		t.Fatal("a troca deveria ser sinalizada como Changed")
	}

	// Close the question and check the score reflects Paris, not Berlim.
	if _, err := f.room.CloseQuestion(); err != nil {
		t.Fatalf("close falhou: %v", err)
	}
	ranking := f.room.Ranking()
	if len(ranking) != 2 {
		t.Fatalf("esperava 2 no ranking, veio %d", len(ranking))
	}
	if ranking[0].Name != "Ana" || ranking[0].Score <= 0 {
		t.Fatalf("Ana deveria liderar com pontos: %+v", ranking)
	}
}

func TestTGAME2_RejectsLateAnswer(t *testing.T) {
	f := newFixture(t, nil)
	ana := f.connect(t, "Ana")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	f.advance(10*time.Second + 600*time.Millisecond) // past limit + grace
	if _, err := f.room.Answer(ana, 0, f.clock); !errors.Is(err, ErrLate) {
		t.Fatalf("esperava ErrLate, veio %v", err)
	}

	// Inside the grace window it still counts.
	f2 := newFixture(t, nil)
	ana2 := f2.connect(t, "Ana")
	if _, err := f2.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	f2.advance(10*time.Second + 400*time.Millisecond)
	if _, err := f2.room.Answer(ana2, 0, f2.clock); err != nil {
		t.Fatalf("dentro do grace deveria aceitar, veio %v", err)
	}
}

func TestTGAME3_ClosesWhenEveryoneAnswered(t *testing.T) {
	f := newFixture(t, nil)
	ana := f.connect(t, "Ana")
	bruno := f.connect(t, "Bruno")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}

	if _, err := f.room.Answer(ana, 0, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	if _, q := f.room.CurrentQuestion(); !q {
		t.Fatal("a pergunta deveria continuar aberta com 1 de 2 respostas")
	}

	if _, err := f.room.Answer(bruno, 1, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	if _, open := f.room.CurrentQuestion(); open {
		t.Fatal("com todos respondidos a pergunta deve fechar")
	}
	var revealed bool
	for _, ev := range f.events {
		if ev.Type == "reveal" {
			revealed = true
		}
	}
	if !revealed {
		t.Fatal("esperava evento reveal")
	}
}

func TestTGAME4_DisconnectedPlayerDoesNotBlockClosing(t *testing.T) {
	f := newFixture(t, nil)
	ana := f.connect(t, "Ana")
	bruno := f.connect(t, "Bruno")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	f.room.DetachSocket(bruno) // Bruno drops
	if _, err := f.room.Answer(ana, 0, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	if _, open := f.room.CurrentQuestion(); open {
		t.Fatal("jogador desconectado não pode travar o fechamento")
	}
}

func TestTGAME5_LockOnFirstTap(t *testing.T) {
	f := newFixture(t, func(c *quiz.Config) { c.LockOnFirstTap = true })
	ana := f.connect(t, "Ana")
	f.connect(t, "Bruno")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	if _, err := f.room.Answer(ana, 0, f.clock); err != nil {
		t.Fatalf("primeira resposta falhou: %v", err)
	}
	if _, err := f.room.Answer(ana, 1, f.clock); !errors.Is(err, ErrLocked) {
		t.Fatalf("esperava ErrLocked, veio %v", err)
	}
}

func TestTGAME6_HiddenLeaderboard(t *testing.T) {
	f := newFixture(t, func(c *quiz.Config) { c.ShowLeaderboard = false })
	ana := f.connect(t, "Ana")
	f.connect(t, "Bruno")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	if _, err := f.room.Answer(ana, 0, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	if _, err := f.room.Answer(ana, 1, f.clock); err != nil {
		f.traceInvalid(t, err)
	}
	if _, err := f.room.CloseQuestion(); err != nil {
		t.Fatalf("close falhou: %v", err)
	}
	for _, ev := range f.events {
		if ev.Type == "leaderboard" {
			t.Fatal("showLeaderboard=false não pode emitir leaderboard")
		}
	}
}

// traceInvalid exists to keep the double-answer case readable: answering twice is
// allowed unless lockOnFirstTap is on.
func (f *fixture) traceInvalid(t *testing.T, err error) {
	t.Helper()
	if errors.Is(err, ErrLocked) {
		return
	}
	t.Fatalf("erro inesperado: %v", err)
}

func TestTick_ClosesAfterDeadline(t *testing.T) {
	f := newFixture(t, nil)
	f.connect(t, "Ana")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	f.advance(9 * time.Second)
	if events := f.room.Tick(f.clock); len(events) != 0 {
		t.Fatalf("não deveria fechar antes do tempo: %v", events)
	}
	f.advance(2 * time.Second)
	events := f.room.Tick(f.clock)
	if len(events) == 0 {
		t.Fatal("esperava fechamento por tempo")
	}
}

func TestNext_AdvancesAndFinishes(t *testing.T) {
	f := newFixture(t, nil)
	ana := f.connect(t, "Ana")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	if _, err := f.room.Answer(ana, 0, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	if _, err := f.room.Next(); err != nil {
		t.Fatalf("next falhou: %v", err)
	}
	q, open := f.room.CurrentQuestion()
	if !open || q.Index != 1 {
		t.Fatalf("esperava a segunda pergunta: %+v", q)
	}
	if _, err := f.room.Answer(ana, 1, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	events, err := f.room.Next()
	if err != nil {
		t.Fatalf("next final falhou: %v", err)
	}
	var finished bool
	for _, ev := range events {
		if ev.Type == "finished" {
			finished = true
		}
	}
	if !finished {
		t.Fatal("esperava evento finished na última pergunta")
	}
	if f.room.Status() != StatusFinished {
		t.Fatalf("status deveria ser finished, veio %s", f.room.Status())
	}
}

func TestFinish_IsIdempotent(t *testing.T) {
	f := newFixture(t, nil)
	ana := f.connect(t, "Ana")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	if _, err := f.room.Answer(ana, 0, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}

	first, _, err := f.room.Finish(f.clock, false)
	if err != nil {
		t.Fatalf("finish falhou: %v", err)
	}
	eventsBefore := len(f.events)
	second, events, err := f.room.Finish(f.clock, false)
	if err != nil {
		t.Fatalf("segundo finish falhou: %v", err)
	}
	if len(events) != 0 || len(f.events) != eventsBefore {
		t.Fatal("finish idempotente não pode emitir novos eventos")
	}
	if len(first.Ranking) != len(second.Ranking) {
		t.Fatal("ranking deveria ser o mesmo no segundo finish")
	}
	if !first.Complete == false {
		t.Fatalf("parada no meio deveria ser incompleta: %+v", first.Complete)
	}
}

func TestResult_IncludesEveryoneAndCounts(t *testing.T) {
	f := newFixture(t, nil)
	ana := f.connect(t, "Ana")
	bruno := f.connect(t, "Bruno")
	carla := f.connect(t, "Carla")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	f.advance(time.Second)
	if _, err := f.room.Answer(ana, 0, f.clock); err != nil { // right
		t.Fatalf("resposta falhou: %v", err)
	}
	if _, err := f.room.Answer(bruno, 1, f.clock); err != nil { // wrong
		t.Fatalf("resposta falhou: %v", err)
	}
	f.room.DetachSocket(carla) // Carla never answers and drops
	if _, err := f.room.CloseQuestion(); err != nil {
		t.Fatalf("close falhou: %v", err)
	}

	res, _, err := f.room.Finish(f.clock, false)
	if err != nil {
		t.Fatalf("finish falhou: %v", err)
	}
	if len(res.Participants) != 3 {
		t.Fatalf("todos os 3 deveriam aparecer no resultado, veio %d", len(res.Participants))
	}
	states := map[string]string{}
	for _, p := range res.Participants {
		states[p.Name] = p.State
	}
	if states["Carla"] != "desconectado" {
		t.Fatalf("Carla deveria constar como desconectada, veio %q", states["Carla"])
	}
	if len(res.Questions) != 1 {
		t.Fatalf("esperava 1 pergunta jogada, veio %d", len(res.Questions))
	}
	q := res.Questions[0]
	if q.Answered != 2 {
		t.Fatalf("esperava 2 respostas na pergunta, veio %d", q.Answered)
	}
	if q.Counts[0] != 1 || q.Counts[1] != 1 {
		t.Fatalf("contagem por alternativa errada: %v", q.Counts)
	}
	if res.Ranking[0].Name != "Ana" {
		t.Fatalf("Ana deveria liderar: %+v", res.Ranking)
	}
}

func TestRanking_TieBreaksByTimeThenArrival(t *testing.T) {
	f := newFixture(t, func(c *quiz.Config) { c.SpeedScoring = false })
	ana := f.connect(t, "Ana")
	bruno := f.connect(t, "Bruno")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	f.advance(time.Second)
	if _, err := f.room.Answer(ana, 0, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	f.advance(2 * time.Second)
	if _, err := f.room.Answer(bruno, 0, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	f.room.Tick(f.clock)
	f.advance(20 * time.Second)
	f.room.Tick(f.clock)

	ranking := f.room.Ranking()
	if ranking[0].Name != "Ana" || ranking[0].Score != ranking[1].Score {
		t.Fatalf("mesmo score, Ana deveria ganhar por tempo: %+v", ranking)
	}
}

func TestRandomizeChoices_MapsShuffledIndexToOriginal(t *testing.T) {
	f := newFixture(t, func(c *quiz.Config) { c.RandomizeChoices = true })
	ana := f.connect(t, "Ana")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}

	q, _ := f.room.CurrentQuestion()
	correctShown := -1
	for _, choice := range q.Choices {
		if choice.Text == "Paris" { // the correct answer of Q1
			correctShown = choice.Index
		}
	}
	if correctShown < 0 {
		t.Fatalf("não achei a alternativa correta na visão do jogador: %+v", q.Choices)
	}
	if _, err := f.room.Answer(ana, correctShown, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	// Answering the only connected player already closes the question.
	if _, err := f.room.CloseQuestion(); err != nil && !errors.Is(err, ErrQuestionClosed) {
		t.Fatalf("close falhou: %v", err)
	}
	if ranking := f.room.Ranking(); ranking[0].Score <= 0 {
		t.Fatalf("acertar pelo índice exibido deveria pontuar: %+v", ranking)
	}
}

func TestReveal_UsesDisplayOrder(t *testing.T) {
	f := newFixture(t, func(c *quiz.Config) { c.RandomizeChoices = true })
	ana := f.connect(t, "Ana")
	bruno := f.connect(t, "Bruno")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	q, _ := f.room.CurrentQuestion()
	correctShown := -1
	for _, choice := range q.Choices {
		if choice.Text == "Paris" {
			correctShown = choice.Index
		}
	}
	if _, err := f.room.Answer(ana, correctShown, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	// Bruno picks another option so the counts can tell the two apart even when
	// the shuffle happens to put the right answer at index 0.
	other := (correctShown + 1) % len(q.Choices)
	if _, err := f.room.Answer(bruno, other, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	reveal, ok := f.room.RevealData()
	if !ok {
		t.Fatal("esperava reveal após fechar")
	}
	if reveal.Correct != correctShown {
		t.Fatalf("o índice correto do reveal precisa estar na ordem exibida: %d vs %d",
			reveal.Correct, correctShown)
	}
	sum := 0
	for _, c := range reveal.Counts {
		sum += c
	}
	if sum != 2 {
		t.Fatalf("as contagens devem somar as respostas: %v", reveal.Counts)
	}
	if reveal.Counts[correctShown] != 1 {
		t.Fatalf("a alternativa correta deveria ter 1 escolha: %v", reveal.Counts)
	}
}

func TestRevealData_AfterLastQuestionDoesNotPanic(t *testing.T) {
	f := newFixture(t, nil)
	f.connect(t, "Ana")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	for i := 0; f.room.Status() == StatusRunning; i++ {
		if i > 10 {
			t.Fatal("a partida não terminou")
		}
		if _, err := f.room.CloseQuestion(); err != nil {
			t.Fatalf("close %d falhou: %v", i, err)
		}
		if _, err := f.room.Next(); err != nil {
			t.Fatalf("next %d falhou: %v", i, err)
		}
	}
	if f.room.Status() != StatusFinished {
		t.Fatalf("status deveria ser finished, veio %s", f.room.Status())
	}

	// After the last question the index points past the end of the deck. There
	// is nothing left to reveal and the call must not index out of range: the
	// admin panel polls this route, so a panic here is a live 500 (regression).
	if reveal, ok := f.room.RevealData(); ok {
		t.Fatalf("não há pergunta para revelar depois do fim, veio %+v", reveal)
	}
}

func TestBan_BlocksNameAndKickDoesNot(t *testing.T) {
	f := newFixture(t, nil)
	ana := f.connect(t, "Ana")
	if err := f.room.Kick(ana); err != nil {
		t.Fatalf("kick falhou: %v", err)
	}
	if _, _, err := f.room.Join("Ana"); err != nil {
		// Kick removes the participant but the name is free again.
		t.Fatalf("jogador expulso deveria poder voltar: %v", err)
	}

	f2 := newFixture(t, nil)
	bruno := f2.connect(t, "Bruno")
	if err := f2.room.Ban(bruno); err != nil {
		t.Fatalf("ban falhou: %v", err)
	}
	if _, _, err := f2.room.Join("Bruno"); !errors.Is(err, ErrBanned) {
		t.Fatalf("esperava ErrBanned, veio %v", err)
	}
	if _, _, err := f2.room.Join("  bruno "); !errors.Is(err, ErrBanned) {
		t.Fatalf("o ban deve ignorar espaços/caixa, veio %v", err)
	}
}

func TestJoin_BlockedWhenDisabledOrAlreadyRunning(t *testing.T) {
	f := newFixture(t, nil)
	f.room.SetStatus(StatusLoaded)
	if _, _, err := f.room.Join("Ana"); !errors.Is(err, ErrNotEnabled) {
		t.Fatalf("quiz desabilitado deveria bloquear, veio %v", err)
	}

	g := newFixture(t, func(c *quiz.Config) { c.AllowLateJoin = false })
	g.connect(t, "Ana")
	if _, err := g.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	if _, _, err := g.room.Join("Late"); !errors.Is(err, ErrAlreadyStarted) {
		t.Fatalf("esperava ErrAlreadyStarted, veio %v", err)
	}

	h := newFixture(t, func(c *quiz.Config) { c.AllowLateJoin = true })
	h.connect(t, "Ana")
	if _, err := h.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	pid, _, err := h.room.Join("Late")
	if err != nil {
		t.Fatalf("late join permitido deveria entrar: %v", err)
	}
	// A late joiner has no answer for the current position and waits.
	if _, ok := h.room.Profile(pid); !ok {
		t.Fatal("perfil do late joiner deveria existir")
	}
}

func TestReopen_ClearsGameState(t *testing.T) {
	f := newFixture(t, nil)
	f.connect(t, "Ana")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	if _, _, err := f.room.Finish(f.clock, false); err != nil {
		t.Fatalf("finish falhou: %v", err)
	}
	f.room.Reopen()
	if f.room.Status() != StatusEnabled {
		t.Fatalf("reabrir deveria voltar a enabled, veio %s", f.room.Status())
	}
	if len(f.room.Participants()) != 0 {
		t.Fatal("reabrir deve limpar os participantes")
	}
}

func TestQuestion_DoesNotExposeAnswer(t *testing.T) {
	f := newFixture(t, nil)
	f.connect(t, "Ana")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	q, _ := f.room.CurrentQuestion()
	// QuestionData has no correct field at all: this test documents the shape.
	if len(q.Choices) == 0 {
		t.Fatal("choices vazias")
	}
	for _, ev := range f.events {
		if ev.Type == "question" {
			if _, isReveal := ev.Data.(RevealData); isReveal {
				t.Fatal("o evento question não pode carregar RevealData")
			}
		}
	}
}

func TestPersonalOutcome_MatchesScoreboard(t *testing.T) {
	f := newFixture(t, nil)
	ana := f.connect(t, "Ana")
	bruno := f.connect(t, "Bruno")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	f.advance(6360 * time.Millisecond)
	if _, err := f.room.Answer(ana, 0, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	if _, err := f.room.Answer(bruno, 1, f.clock); err != nil {
		t.Fatalf("resposta falhou: %v", err)
	}
	choice, points := f.room.PersonalOutcome(ana)
	if choice != 0 {
		t.Fatalf("alternativa devolvida: %d", choice)
	}
	ranking := f.room.Ranking()
	if points != ranking[0].Score {
		t.Fatalf("Pontos da revelação (%d) divergem do placar (%d)", points, ranking[0].Score)
	}
}
