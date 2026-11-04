// Package admin owns everything the panel needs before a game exists: the boot
// token, the quiz directory scan, the per-boot id and the quiz state machine.
//
// State lives in memory only (specs/16 R3). Restarting the process gives every
// quiz a new id and forgets every game in progress.
package admin

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"quaquaquiz/internal/quiz"
)

// QuizFilePattern is what the scanner looks for (specs/17 §2).
const QuizFilePattern = ".qqq.yaml"

// ExampleFileName is written when the directory has no quiz at all (V-14).
const ExampleFileName = "exemplo" + QuizFilePattern

// ID bounds: four digits, positive (specs/18 §2.4 / P-39).
const (
	MinID = 1000
	MaxID = 9999
)

// DefaultScanTTL is how long a scan is considered fresh (V-12: list refresh).
const DefaultScanTTL = 3 * time.Second

// State is the quiz lifecycle from specs/19 §1.
type State string

const (
	StateLoaded   State = "loaded"
	StateEnabled  State = "enabled"
	StateRunning  State = "running"
	StateFinished State = "finished"
)

// Errors returned by the store. They are matched by the HTTP layer.
var (
	ErrNotFound      = errors.New("quiz não encontrado")
	ErrInvalidState  = errors.New("estado inválido para esta ação")
	ErrQuizInvalid   = errors.New("quiz inválido: corrija o arquivo antes")
	ErrIDExhausted   = errors.New("não há id livre")
	ErrFileExists    = errors.New("já existe um quiz com esse nome de arquivo")
	ErrNotRunning    = errors.New("o quiz não está em andamento")
	ErrAlreadyStated = errors.New("o quiz já está nesse estado")
)

// Entry is one quiz known to the panel.
type Entry struct {
	ID    int
	File  string
	State State
	// Quiz is nil when the file could not be parsed or is invalid.
	Quiz *quiz.Quiz
	// Err is the human readable reason the file cannot be played.
	Err string
}

// Valid reports whether the entry can be enabled for players.
func (e *Entry) Valid() bool { return e.Quiz != nil && e.Err == "" }

// Name returns the quiz name, or the file name when it cannot be read.
func (e *Entry) Name() string {
	if e.Quiz != nil && e.Quiz.Name != "" {
		return e.Quiz.Name
	}
	return e.File
}

// Warnings surfaces the parser warnings to the panel.
func (e *Entry) Warnings() []string {
	if e.Quiz == nil {
		return nil
	}
	return e.Quiz.Warnings
}

// Store keeps the scanned quizzes and their state.
type Store struct {
	mu       sync.Mutex
	dir      string
	entries  []*Entry
	byID     map[int]*Entry
	lastScan time.Time
	ttl      time.Duration
	now      func() time.Time
	newID    func(existing map[int]bool) (int, error)
}

// NewStore builds a store over dir. The first scan happens lazily.
func NewStore(dir string) *Store {
	return &Store{
		dir:   dir,
		byID:  make(map[int]*Entry),
		ttl:   DefaultScanTTL,
		now:   time.Now,
		newID: randomID,
	}
}

// SetNow overrides the clock (tests).
func (s *Store) SetNow(fn func() time.Time) { s.mu.Lock(); s.now = fn; s.mu.Unlock() }

// SetScanTTL overrides how long a scan is reused (tests).
func (s *Store) SetScanTTL(d time.Duration) { s.mu.Lock(); s.ttl = d; s.mu.Unlock() }

// SetIDGen overrides the id generator so tests can force collisions.
func (s *Store) SetIDGen(fn func(existing map[int]bool) (int, error)) {
	s.mu.Lock()
	s.newID = fn
	s.mu.Unlock()
}

// Dir is the directory being scanned.
func (s *Store) Dir() string { return s.dir }

// Refresh rescans when the last scan is older than the TTL. Callers use it on
// every list request, so a new file shows up without restarting.
func (s *Store) Refresh() error {
	s.mu.Lock()
	fresh := s.now().Sub(s.lastScan) < s.ttl && !s.lastScan.IsZero()
	s.mu.Unlock()
	if fresh {
		return nil
	}
	return s.Scan()
}

// Scan reads the directory and updates the entries. Ids of known files are
// preserved; new files get a fresh id; deleted files disappear (unless the quiz
// is running, so the panel can still show its result).
func (s *Store) Scan() error {
	files, err := s.quizFiles()
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if len(files) == 0 {
		// V-14: a fresh directory gets an example so the app is usable at once.
		if werr := s.writeExampleLocked(); werr == nil {
			entries, lerr := s.readFiles()
			if lerr == nil {
				s.applyLocked(entries, files)
				s.lastScan = s.now()
				return nil
			}
		}
	}

	entries, err := s.readFiles()
	if err != nil {
		return err
	}
	s.applyLocked(entries, files)
	s.lastScan = s.now()
	return nil
}

// applyLocked keeps ids stable, drops vanished files and inserts new ones.
// s.mu must be held.
func (s *Store) applyLocked(entries []*Entry, files []string) {
	previous := make(map[string]*Entry, len(s.entries))
	for _, e := range s.entries {
		previous[e.File] = e
	}

	used := make(map[int]bool, len(entries))
	next := make([]*Entry, 0, len(entries))
	for _, fresh := range entries {
		if old, ok := previous[fresh.File]; ok {
			fresh.ID = old.ID
			fresh.State = old.State
			// A running quiz never goes back to loaded because the file changed.
			if fresh.State == "" {
				fresh.State = StateLoaded
			}
		}
		if fresh.ID == 0 {
			id, err := s.newID(used)
			if err != nil {
				fresh.ID = 0
			}
			fresh.ID = id
		}
		if fresh.ID != 0 {
			used[fresh.ID] = true
		}
		if fresh.State == "" {
			fresh.State = StateLoaded
		}
		next = append(next, fresh)
	}

	// Keep entries whose file vanished but that are mid-game (data is in memory).
	present := make(map[string]bool, len(files))
	for _, f := range files {
		present[f] = true
	}
	for _, old := range s.entries {
		if present[old.File] {
			continue
		}
		if old.State == StateRunning || old.State == StateEnabled {
			next = append(next, old)
		}
	}

	sort.Slice(next, func(i, j int) bool { return next[i].File < next[j].File })
	s.entries = next
	s.byID = make(map[int]*Entry, len(next))
	for _, e := range next {
		if e.ID != 0 {
			s.byID[e.ID] = e
		}
	}
}

// readFiles parses every quiz file. One broken file never hides the others.
func (s *Store) readFiles() ([]*Entry, error) {
	dirEntries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var out []*Entry
	for _, de := range dirEntries {
		if de.IsDir() || !strings.HasSuffix(de.Name(), QuizFilePattern) {
			continue
		}
		path := filepath.Join(s.dir, de.Name())
		parsed, errs := quiz.ParseFile(path)
		entry := &Entry{File: de.Name(), Quiz: parsed}
		if len(errs) > 0 {
			entry.Quiz = parsed
			entry.Err = errs.Error()
		}
		out = append(out, entry)
	}
	return out, nil
}

func (s *Store) quizFiles() ([]string, error) {
	dirEntries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var files []string
	for _, de := range dirEntries {
		if !de.IsDir() && strings.HasSuffix(de.Name(), QuizFilePattern) {
			files = append(files, de.Name())
		}
	}
	sort.Strings(files)
	return files, nil
}

// List returns a stable snapshot sorted by file name.
func (s *Store) List() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Entry, 0, len(s.entries))
	for _, e := range s.entries {
		out = append(out, *e)
	}
	return out
}

// Lookup returns a copy of the entry for id.
func (s *Store) Lookup(id int) (Entry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.byID[id]
	if !ok {
		return Entry{}, false
	}
	return *e, true
}

// SetState performs a validated transition and returns the new state.
func (s *Store) SetState(id int, want State) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	e, ok := s.byID[id]
	if !ok {
		return "", ErrNotFound
	}
	if !allowed(e.State, want) {
		return e.State, fmt.Errorf("%w: %s -> %s", ErrInvalidState, e.State, want)
	}
	if want == StateEnabled && !e.Valid() {
		return e.State, ErrQuizInvalid
	}
	e.State = want
	return e.State, nil
}

// allowed encodes the transitions of specs/19 §1 (L-2, L-3, L-5, L-8).
func allowed(from, to State) bool {
	switch from {
	case StateLoaded:
		return to == StateEnabled
	case StateEnabled:
		return to == StateRunning || to == StateLoaded
	case StateRunning:
		return to == StateFinished || to == StateLoaded
	case StateFinished:
		return to == StateLoaded
	}
	return false
}

// Snapshot is the read model handed to the HTTP layer.
type Snapshot struct {
	ID            int
	File          string
	Name          string
	State         State
	QuestionCount int
	Error         string
	Warnings      []string
}

// Snapshots lists the entries ready for serialization.
func (s *Store) Snapshots() []Snapshot {
	list := s.List()
	out := make([]Snapshot, 0, len(list))
	for _, e := range list {
		count := 0
		if e.Quiz != nil {
			count = len(e.Quiz.Questions)
		}
		out = append(out, Snapshot{
			ID:            e.ID,
			File:          e.File,
			Name:          e.Name(),
			State:         e.State,
			QuestionCount: count,
			Error:         e.Err,
			Warnings:      e.Warnings(),
		})
	}
	return out
}

// randomID draws a free four digit id, retrying on collision (D-10).
func randomID(existing map[int]bool) (int, error) {
	const attempts = 200
	for i := 0; i < attempts; i++ {
		var buf [8]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return 0, err
		}
		n := binary.BigEndian.Uint64(buf[:])
		id := MinID + int(n%uint64(MaxID-MinID+1))
		if !existing[id] {
			return id, nil
		}
	}
	return 0, ErrIDExhausted
}

func (s *Store) writeExampleLocked() error {
	q := exampleQuiz()
	data, err := q.Write()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.dir, ExampleFileName), data, 0o644)
}

func exampleQuiz() *quiz.Quiz {
	cfg := quiz.DefaultConfig()
	cfg.QuestionTime = 20 * time.Second
	return &quiz.Quiz{
		Name:   "Exemplo: capitais",
		Config: cfg,
		Questions: []quiz.Question{
			{Prompt: "Qual é a capital da França?", Correct: 0, Choices: []string{"Paris", "Londres", "Berlim", "Madrid"}},
			{Prompt: "Qual é a capital do Brasil?", Correct: 1, Choices: []string{"Rio de Janeiro", "Brasília", "Salvador", "Recife"}},
			{Prompt: "Qual é a capital do Japão?", Correct: 2, Choices: []string{"Osaka", "Kyoto", "Tóquio", "Seul"}},
		},
	}
}
