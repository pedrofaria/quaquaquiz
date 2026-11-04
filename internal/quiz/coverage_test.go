package quiz

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// This file covers the edge branches that the T-QV catalog does not spell out:
// the goal is 100% coverage of internal/quiz (specs/11 §3).

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestRender_FailsWithBrokenWriter(t *testing.T) {
	q, errs := Parse([]byte(minimal))
	if len(errs) > 0 {
		t.Fatalf("fixture inválida: %v", errs)
	}
	if err := render(failingWriter{err: errors.New("disco cheio")}, q); err == nil {
		t.Fatal("esperava erro de render com writer quebrado")
	}
}

func TestValidate_RejectsLongName(t *testing.T) {
	_, errs := parse(t, "name: "+strings.Repeat("a", MaxNameChars+1)+
		"\nquestions:\n  - prompt: P?\n    correct: 0\n    choices: [a, b]\n")
	mustFailWith(t, errs, "name")
}

func TestValidate_RejectsLongChoice(t *testing.T) {
	_, errs := parse(t, "name: X\nquestions:\n  - prompt: P?\n    correct: 0\n    choices: [\""+
		strings.Repeat("a", MaxChoiceChars+1)+"\", b]\n")
	mustFailWith(t, errs, "questions[0].choices[0]")
}

func TestValidate_RejectsSubSecondDuration(t *testing.T) {
	_, errs := parse(t, "name: X\nconfig:\n  questionTime: 1500ms\n"+
		"questions:\n  - prompt: P?\n    correct: 0\n    choices: [a, b]\n")
	mustFailWith(t, errs, "config.questionTime")
	if !strings.Contains(errs.Error(), "múltiplos de 1s") {
		t.Fatalf("mensagem inesperada: %v", errs)
	}
}

func TestValidate_CorrectWithNoChoices(t *testing.T) {
	_, errs := parse(t, "name: X\nquestions:\n  - prompt: P?\n    correct: 0\n")
	mustFailWith(t, errs, "questions[0].correct")
	if !strings.Contains(errs.Error(), "não tem alternativas") {
		t.Fatalf("mensagem deve explicar a ausência de alternativas: %v", errs)
	}
}

func TestUnknownFieldWarnings_IgnoresOddShapes(t *testing.T) {
	// The helper walks raw YAML nodes, so it must survive shapes that the typed
	// unmarshal would reject: non-mapping root, scalar where a block is expected,
	// sequence item that is not a mapping.
	cases := []string{
		`- apenas uma lista`,
		"config: 5",
		"questions: 3",
		"questions:\n  - apenas-texto",
		"name: X",
		"",
		"name: [\n  - : :",
	}
	for _, src := range cases {
		if got := unknownFieldWarnings([]byte(src)); len(got) != 0 {
			t.Fatalf("não esperava warnings para %q: %v", src, got)
		}
	}
}

func TestRootNotAMapping_IsValidationError(t *testing.T) {
	// A file that is a list (not a quiz object) must fail with a clear error,
	// never panic and never be silently accepted.
	q, errs := Parse([]byte("- apenas uma lista\n"))
	if len(errs) == 0 {
		t.Fatal("esperava erro de validação")
	}
	if errs[0].Path != "arquivo" {
		t.Fatalf("erro deveria apontar o arquivo, veio %q", errs[0].Path)
	}
	if len(q.Warnings) != 0 {
		t.Fatalf("não esperava warnings: %v", q.Warnings)
	}
}

func TestBaseName(t *testing.T) {
	cases := map[string]string{
		"/tmp/a/b/quiz.qqq.yaml":   "quiz.qqq.yaml",
		`C:\quizzes\quiz.qqq.yaml`: "quiz.qqq.yaml",
		"quiz.qqq.yaml":            "quiz.qqq.yaml",
	}
	for in, want := range cases {
		if got := baseName(in); got != want {
			t.Fatalf("baseName(%q) = %q, esperava %q", in, got, want)
		}
	}
}

func TestParseFile_UsesBaseNameFromPath(t *testing.T) {
	q, errs := ParseFile(filepath.Join("testdata", "sample.qqq.yaml"))
	if len(errs) > 0 {
		t.Fatalf("erros inesperados: %v", errs)
	}
	if strings.ContainsAny(q.File, `/\`) {
		t.Fatalf("File não deveria conter separador de caminho: %q", q.File)
	}
}

func TestWrite_KeepsQuestionOrder(t *testing.T) {
	src := `name: Ordem
questions:
  - prompt: primeira
    correct: 0
    choices: [a, b]
  - prompt: segunda
    correct: 1
    choices: [c, d]
  - prompt: terceira
    correct: 0
    choices: [e, f]
`
	q, errs := Parse([]byte(src))
	if len(errs) > 0 {
		t.Fatalf("erros inesperados: %v", errs)
	}
	out, err := q.Write()
	if err != nil {
		t.Fatalf("Write falhou: %v", err)
	}
	text := string(out)
	first := strings.Index(text, "primeira")
	second := strings.Index(text, "segunda")
	third := strings.Index(text, "terceira")
	if !(first < second && second < third) {
		t.Fatalf("ordem das perguntas mudou:\n%s", text)
	}
}

func TestDefaultsSurviveRoundTrip(t *testing.T) {
	q, errs := Parse([]byte(minimal))
	if len(errs) > 0 {
		t.Fatalf("erros inesperados: %v", errs)
	}
	out, err := q.Write()
	if err != nil {
		t.Fatalf("Write falhou: %v", err)
	}
	// The written file spells every config value, so a human can read the rules.
	for _, want := range []string{"randomizeChoices: true", "speedScoring: true", "questionTime: 30s"} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("saída deveria conter %q:\n%s", want, out)
		}
	}
	again, errs := Parse(out)
	if len(errs) > 0 {
		t.Fatalf("releitura falhou: %v", errs)
	}
	if again.Config.QuestionTime != 30*time.Second {
		t.Fatalf("questionTime perdido no round-trip: %v", again.Config.QuestionTime)
	}
}
