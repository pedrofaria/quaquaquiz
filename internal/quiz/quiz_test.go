package quiz

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Test IDs follow specs/11 §4.1 (T-QV-1 … T-QV-8) so the spec and the suite
// can be read side by side.

var update = flag.Bool("update", false, "rewrite golden files")

const minimal = `name: Capitais
questions:
  - prompt: Qual é a capital da França?
    correct: 0
    choices: [Paris, Londres]
`

func parse(t *testing.T, src string) (*Quiz, Errors) {
	t.Helper()
	return Parse([]byte(src))
}

func mustFailWith(t *testing.T, errs Errors, wantPath string) {
	t.Helper()
	if len(errs) == 0 {
		t.Fatalf("esperava erro em %s, não veio nenhum", wantPath)
	}
	for _, err := range errs {
		if err.Path == wantPath {
			return
		}
	}
	t.Fatalf("esperava erro em %s; vieram: %v", wantPath, errs)
}

func TestTQV1_RejectsCorrectOutOfRange(t *testing.T) {
	_, errs := parse(t, `name: X
questions:
  - prompt: P?
    correct: 7
    choices: [a, b, c, d]
`)
	mustFailWith(t, errs, "questions[0].correct")
	if !strings.Contains(errs.Error(), "0..3") {
		t.Fatalf("a mensagem deve citar o intervalo válido, veio: %v", errs)
	}

	// Negative index is also out of range, and must not panic.
	_, errs = parse(t, `name: X
questions:
  - prompt: P?
    correct: -1
    choices: [a, b]
`)
	mustFailWith(t, errs, "questions[0].correct")
}

func TestTQV2_RejectsEmptyPrompt(t *testing.T) {
	_, errs := parse(t, `name: X
questions:
  - prompt: "   "
    correct: 0
    choices: [a, b]
`)
	mustFailWith(t, errs, "questions[0].prompt")
}

func TestTQV3_RejectsWrongChoiceCount(t *testing.T) {
	_, errs := parse(t, `name: X
questions:
  - prompt: P?
    correct: 0
    choices: [só uma]
`)
	mustFailWith(t, errs, "questions[0].choices")

	many := "a, b, c, d, e, f, g"
	_, errs = parse(t, `name: X
questions:
  - prompt: P?
    correct: 0
    choices: [`+many+`]
`)
	mustFailWith(t, errs, "questions[0].choices")
	if !strings.Contains(errs.Error(), "2 a 6") {
		t.Fatalf("mensagem deve citar 2 a 6, veio: %v", errs)
	}
}

func TestTQV4_RejectsInvalidQuestionTime(t *testing.T) {
	cases := []string{`questionTime: "30"`, `questionTime: abc`, `questionTime: 0s`, `questionTime: -5s`}
	for _, line := range cases {
		src := "name: X\nconfig:\n  " + line + "\nquestions:\n  - prompt: P?\n    correct: 0\n    choices: [a, b]\n"
		_, errs := parse(t, src)
		mustFailWith(t, errs, "config.questionTime")
	}
}

func TestTQV5_AppliesDefaultsWhenConfigIsAbsent(t *testing.T) {
	q, errs := parse(t, minimal)
	if len(errs) > 0 {
		t.Fatalf("erros inesperados: %v", errs)
	}
	want := DefaultConfig()
	if q.Config != want {
		t.Fatalf("esperava defaults %+v, veio %+v", want, q.Config)
	}
	// Spot check the decisions of specs/21 V-06.
	if q.Config.RandomizeChoices != true || q.Config.RandomizeQuestions != false {
		t.Fatalf("defaults de randomize errados: %+v", q.Config)
	}
	if q.Config.QuestionTime != 30*time.Second {
		t.Fatalf("questionTime default deveria ser 30s, veio %v", q.Config.QuestionTime)
	}
}

func TestTQV6_UnknownKeyWarnsButLoads(t *testing.T) {
	q, errs := parse(t, `name: X
config:
  questionTime: 20s
  randomizeQuestion: true
theme: dark
questions:
  - prompt: P?
    correct: 0
    choices: [a, b]
    timer: 5
`)
	if len(errs) > 0 {
		t.Fatalf("campo desconhecido não pode ser erro fatal: %v", errs)
	}
	joined := strings.Join(q.Warnings, "\n")
	for _, want := range []string{"config.randomizeQuestion", "theme", "questions[0].timer"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("faltou warning para %s; veio:\n%s", want, joined)
		}
	}
	if !q.Publishable() {
		t.Fatal("quiz com warnings ainda deve ser publicável")
	}
	if q.Config.QuestionTime != 20*time.Second {
		t.Fatalf("as chaves conhecidas devem continuar valendo, veio %v", q.Config.QuestionTime)
	}
}

func TestTQV7_RoundTripIsStable(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "sample.qqq.yaml"))
	if err != nil {
		t.Fatalf("fixture ausente: %v", err)
	}
	first, errs := Parse(data)
	if len(errs) > 0 {
		t.Fatalf("a fixture de referência deve ser válida: %v", errs)
	}

	out, werr := first.Write()
	if werr != nil {
		t.Fatalf("Write falhou: %v", werr)
	}

	golden := filepath.Join("testdata", "golden", "sample.written.yaml")
	if *update {
		if err := os.WriteFile(golden, out, 0o644); err != nil {
			t.Fatalf("não consegui atualizar o golden: %v", err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("golden ausente (rode com -update): %v", err)
	}
	if string(out) != string(want) {
		t.Fatalf("saída diferente do golden.\n--- obtido ---\n%s\n--- golden ---\n%s", out, want)
	}

	second, errs := Parse(out)
	if len(errs) > 0 {
		t.Fatalf("o YAML reescrito precisa continuar válido: %v", errs)
	}
	if second.Name != first.Name || len(second.Questions) != len(first.Questions) {
		t.Fatalf("round-trip perdeu conteúdo: %+v vs %+v", first, second)
	}
	if second.Config != first.Config {
		t.Fatalf("round-trip perdeu config: %+v vs %+v", first.Config, second.Config)
	}
	for i := range first.Questions {
		if first.Questions[i].Correct != second.Questions[i].Correct {
			t.Fatalf("pergunta %d perdeu o índice correto", i)
		}
		if strings.Join(first.Questions[i].Choices, "|") != strings.Join(second.Questions[i].Choices, "|") {
			t.Fatalf("pergunta %d perdeu alternativas", i)
		}
	}
}

func TestTQV8_KeepsAccentsAndEmoji(t *testing.T) {
	src := `name: História do Brasil 🇧🇷
questions:
  - prompt: Quem proclamou a República? "Deodoro"?
    correct: 1
    choices:
      - "D. Pedro II"
      - "Deodoro da Fonseca"
`
	q, errs := parse(t, src)
	if len(errs) > 0 {
		t.Fatalf("erros inesperados: %v", errs)
	}
	out, err := q.Write()
	if err != nil {
		t.Fatalf("Write falhou: %v", err)
	}
	again, errs := Parse(out)
	if len(errs) > 0 {
		t.Fatalf("releitura falhou: %v", errs)
	}
	if again.Name != q.Name {
		t.Fatalf("nome perdeu acento/emoji: %q", again.Name)
	}
	if again.Questions[0].Prompt != q.Questions[0].Prompt {
		t.Fatalf("enunciado perdeu aspas: %q", again.Questions[0].Prompt)
	}
	if again.Questions[0].Choices[1] != "Deodoro da Fonseca" {
		t.Fatalf("alternativa perdida: %q", again.Questions[0].Choices[1])
	}
}

func TestValidate_StructuralErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		path string
	}{
		{"sem nome", "questions:\n  - prompt: P?\n    correct: 0\n    choices: [a, b]\n", "name"},
		{"sem perguntas", "name: X\n", "questions"},
		{"alternativa vazia", "name: X\nquestions:\n  - prompt: P?\n    correct: 0\n    choices: [a, \"  \"]\n", "questions[0].choices[1]"},
		{"prompt longo", "name: X\nquestions:\n  - prompt: \"" + strings.Repeat("a", 301) + "\"\n    correct: 0\n    choices: [a, b]\n", "questions[0].prompt"},
	}
	for _, tc := range cases {
		_, errs := parse(t, tc.src)
		if len(errs) == 0 {
			t.Fatalf("%s: esperava erro", tc.name)
		}
		mustFailWith(t, errs, tc.path)
	}
}

func TestParse_EmptyFile(t *testing.T) {
	_, errs := Parse([]byte(""))
	if len(errs) == 0 || errs[0].Path != "arquivo" {
		t.Fatalf("arquivo vazio deve dar erro claro, veio: %v", errs)
	}
}

func TestParse_BrokenYAML(t *testing.T) {
	_, errs := Parse([]byte("name: [\n  - : :"))
	if len(errs) == 0 || !strings.Contains(errs.Error(), "YAML inválido") {
		t.Fatalf("YAML quebrado deve dar erro de parse, veio: %v", errs)
	}
}

func TestParseFile_SetsFileAndIsPublishable(t *testing.T) {
	q, errs := ParseFile(filepath.Join("testdata", "sample.qqq.yaml"))
	if len(errs) > 0 {
		t.Fatalf("erros inesperados: %v", errs)
	}
	if q.File != "sample.qqq.yaml" {
		t.Fatalf("File deveria ser o nome base, veio %q", q.File)
	}
	if !q.Publishable() {
		t.Fatal("a fixture deve ser publicável")
	}
	if q.Name != "Nome do quiz" {
		t.Fatalf("nome inesperado: %q", q.Name)
	}
	if len(q.Questions) != 1 || q.Questions[0].Correct != 0 {
		t.Fatalf("conteúdo inesperado: %+v", q.Questions)
	}
}

func TestParseFile_Missing(t *testing.T) {
	_, errs := ParseFile(filepath.Join("testdata", "nao-existe.qqq.yaml"))
	if len(errs) == 0 {
		t.Fatal("arquivo inexistente deve virar erro de validação, não panic")
	}
}

func TestErrorsAreSortedAndReadable(t *testing.T) {
	_, errs := parse(t, `name: ""
questions:
  - prompt: ""
    correct: 9
    choices: [a]
`)
	if len(errs) < 3 {
		t.Fatalf("esperava vários erros, vieram %d: %v", len(errs), errs)
	}
	for i := 1; i < len(errs); i++ {
		if errs[i-1].Path > errs[i].Path {
			t.Fatalf("erros deveriam vir ordenados por caminho: %v", errs)
		}
	}
	if !strings.Contains(errs.Error(), "questions[0].prompt") {
		t.Fatalf("Error() deve concatenar os caminhos: %v", errs)
	}
}
