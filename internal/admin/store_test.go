package admin

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const validQuiz = `name: Capitais
questions:
  - prompt: Qual é a capital da França?
    correct: 0
    choices: [Paris, Londres]
`

func writeQuiz(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("não consegui escrever %s: %v", name, err)
	}
}

func newStore(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	return NewStore(dir), dir
}

func TestTADM2_AssignsUniqueFourDigitIDs(t *testing.T) {
	s, dir := newStore(t)
	writeQuiz(t, dir, "a.qqq.yaml", validQuiz)
	writeQuiz(t, dir, "b.qqq.yaml", validQuiz)

	if err := s.Scan(); err != nil {
		t.Fatalf("scan falhou: %v", err)
	}
	list := s.List()
	if len(list) != 2 {
		t.Fatalf("esperava 2 quizzes, veio %d", len(list))
	}
	seen := map[int]bool{}
	for _, e := range list {
		if e.ID < MinID || e.ID > MaxID {
			t.Fatalf("id fora da faixa 1000..9999: %d", e.ID)
		}
		if seen[e.ID] {
			t.Fatalf("id repetido: %d", e.ID)
		}
		seen[e.ID] = true
	}

	// Ids must survive a rescan of the same files.
	first := map[string]int{}
	for _, e := range list {
		first[e.File] = e.ID
	}
	if err := s.Scan(); err != nil {
		t.Fatalf("rescan falhou: %v", err)
	}
	for _, e := range s.List() {
		if first[e.File] != e.ID {
			t.Fatalf("id de %s mudou no rescan: %d -> %d", e.File, first[e.File], e.ID)
		}
	}
}

func TestTADM2_RetriesOnCollision(t *testing.T) {
	s, dir := newStore(t)
	writeQuiz(t, dir, "a.qqq.yaml", validQuiz)
	writeQuiz(t, dir, "b.qqq.yaml", validQuiz)

	calls := 0
	s.SetIDGen(func(existing map[int]bool) (int, error) {
		calls++
		// Always offer 1111 first: the second quiz must get a different id.
		if !existing[1111] {
			return 1111, nil
		}
		return 2222, nil
	})
	if err := s.Scan(); err != nil {
		t.Fatalf("scan falhou: %v", err)
	}
	ids := map[int]bool{}
	for _, e := range s.List() {
		ids[e.ID] = true
	}
	if !ids[1111] || !ids[2222] {
		t.Fatalf("esperava ids 1111 e 2222 (retry na colisão), veio %v", ids)
	}
	if calls < 2 {
		t.Fatalf("gerador deveria ser chamado ao menos 2x, foi %d", calls)
	}
}

func TestTADM3_BrokenFileDoesNotHideOthers(t *testing.T) {
	s, dir := newStore(t)
	writeQuiz(t, dir, "bom.qqq.yaml", validQuiz)
	writeQuiz(t, dir, "quebrado.qqq.yaml", "name: X\nquestions:\n  - prompt: P?\n    correct: 9\n    choices: [a, b]\n")

	if err := s.Scan(); err != nil {
		t.Fatalf("scan falhou: %v", err)
	}
	list := s.List()
	if len(list) != 2 {
		t.Fatalf("esperava 2 entradas (uma com erro), veio %d", len(list))
	}
	var broken, good *Entry
	for i := range list {
		switch list[i].File {
		case "quebrado.qqq.yaml":
			broken = &list[i]
		case "bom.qqq.yaml":
			good = &list[i]
		}
	}
	if good == nil || !good.Valid() {
		t.Fatal("o quiz bom deveria estar válido")
	}
	if broken == nil || broken.Valid() {
		t.Fatal("o quiz quebrado deveria estar inválido")
	}
	if !strings.Contains(broken.Err, "questions[0].correct") {
		t.Fatalf("o erro deveria citar o campo, veio %q", broken.Err)
	}
}

func TestTADM4_EmptyDirectoryGetsExample(t *testing.T) {
	s, dir := newStore(t)
	if err := s.Scan(); err != nil {
		t.Fatalf("scan falhou: %v", err)
	}
	path := filepath.Join(dir, ExampleFileName)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("esperava %s criado: %v", ExampleFileName, err)
	}
	list := s.List()
	if len(list) != 1 || !list[0].Valid() {
		t.Fatalf("esperava 1 quiz de exemplo válido, veio %+v", list)
	}
	if list[0].Quiz == nil || len(list[0].Quiz.Questions) == 0 {
		t.Fatal("o exemplo precisa ter perguntas")
	}
}

func TestTADM5_NewFileAppearsAfterTTL(t *testing.T) {
	s, dir := newStore(t)
	now := time.Unix(1_700_000_000, 0)
	s.SetNow(func() time.Time { return now })
	s.SetScanTTL(time.Second)

	writeQuiz(t, dir, "a.qqq.yaml", validQuiz)
	if err := s.Refresh(); err != nil {
		t.Fatalf("refresh falhou: %v", err)
	}
	if len(s.List()) != 1 {
		t.Fatalf("esperava 1 quiz, veio %d", len(s.List()))
	}

	writeQuiz(t, dir, "novo.qqq.yaml", validQuiz)
	// Still fresh: no rescan yet.
	if err := s.Refresh(); err != nil {
		t.Fatalf("refresh falhou: %v", err)
	}
	if len(s.List()) != 1 {
		t.Fatalf("não deveria reescanear antes do TTL, veio %d", len(s.List()))
	}

	now = now.Add(2 * time.Second)
	if err := s.Refresh(); err != nil {
		t.Fatalf("refresh falhou: %v", err)
	}
	if len(s.List()) != 2 {
		t.Fatalf("arquivo novo deveria aparecer após o TTL, veio %d", len(s.List()))
	}
}

func TestStateMachine_Transitions(t *testing.T) {
	s, dir := newStore(t)
	writeQuiz(t, dir, "a.qqq.yaml", validQuiz)
	if err := s.Scan(); err != nil {
		t.Fatalf("scan falhou: %v", err)
	}
	id := s.List()[0].ID

	if _, err := s.SetState(id, StateRunning); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("loaded -> running deveria falhar, veio %v", err)
	}
	if st, err := s.SetState(id, StateEnabled); err != nil || st != StateEnabled {
		t.Fatalf("loaded -> enabled falhou: %v", err)
	}
	if st, err := s.SetState(id, StateRunning); err != nil || st != StateRunning {
		t.Fatalf("enabled -> running falhou: %v", err)
	}
	if st, err := s.SetState(id, StateFinished); err != nil || st != StateFinished {
		t.Fatalf("running -> finished falhou: %v", err)
	}
	if st, err := s.SetState(id, StateLoaded); err != nil || st != StateLoaded {
		t.Fatalf("finished -> loaded falhou: %v", err)
	}
	if _, err := s.SetState(9999, StateEnabled); !errors.Is(err, ErrNotFound) {
		t.Fatalf("id inexistente deveria dar ErrNotFound, veio %v", err)
	}
}

func TestEnable_RejectsInvalidQuiz(t *testing.T) {
	s, dir := newStore(t)
	writeQuiz(t, dir, "quebrado.qqq.yaml", "name: X\nquestions: []\n")
	if err := s.Scan(); err != nil {
		t.Fatalf("scan falhou: %v", err)
	}
	id := s.List()[0].ID
	if _, err := s.SetState(id, StateEnabled); !errors.Is(err, ErrQuizInvalid) {
		t.Fatalf("habilitar quiz inválido deveria falhar, veio %v", err)
	}
}

func TestRunningQuizSurvivesFileDeletion(t *testing.T) {
	s, dir := newStore(t)
	writeQuiz(t, dir, "a.qqq.yaml", validQuiz)
	if err := s.Scan(); err != nil {
		t.Fatalf("scan falhou: %v", err)
	}
	id := s.List()[0].ID
	if _, err := s.SetState(id, StateEnabled); err != nil {
		t.Fatalf("enable falhou: %v", err)
	}
	if _, err := s.SetState(id, StateRunning); err != nil {
		t.Fatalf("start falhou: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "a.qqq.yaml")); err != nil {
		t.Fatalf("remover arquivo: %v", err)
	}
	s.SetScanTTL(0)
	if err := s.Refresh(); err != nil {
		t.Fatalf("refresh falhou: %v", err)
	}
	if _, ok := s.Lookup(id); !ok {
		t.Fatal("quiz em andamento não pode desaparecer da lista")
	}
}

func TestLookup_IsACopy(t *testing.T) {
	s, dir := newStore(t)
	writeQuiz(t, dir, "a.qqq.yaml", validQuiz)
	if err := s.Scan(); err != nil {
		t.Fatalf("scan falhou: %v", err)
	}
	entry, ok := s.Lookup(s.List()[0].ID)
	if !ok {
		t.Fatal("deveria encontrar o quiz")
	}
	entry.State = StateRunning
	if s.List()[0].State != StateLoaded {
		t.Fatal("Lookup deve devolver cópia, não o ponteiro interno")
	}
}
