package result

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"quaquaquiz/internal/quiz"
	"quaquaquiz/internal/session"
)

func sampleResult() session.Result {
	cfg := quiz.DefaultConfig()
	cfg.QuestionTime = 30 * time.Second
	start := time.Date(2026, 11, 3, 22, 15, 0, 0, time.Local)
	return session.Result{
		QuizID:    4821,
		QuizName:  "Capitais do mundo",
		File:      "capitais.qqq.yaml",
		Config:    cfg,
		StartedAt: start,
		EndedAt:   start.Add(102 * time.Second),
		Complete:  true,
		Total:     2,
		Played:    2,
		Ranking: []session.RankRow{
			{Rank: 1, Name: "Ana", Score: 3050, State: "conectado"},
			{Rank: 2, Name: "Diego | Silva", Score: 1950, State: "desconectado"},
		},
		Participants: []session.ParticipantResult{
			{Name: "Ana", Score: 3050, Correct: 2, TotalMs: 8000, State: "conectado", Rank: 1},
			{Name: "Diego | Silva", Score: 1950, Correct: 1, TotalMs: 6000, State: "desconectado", Rank: 2},
		},
		Questions: []session.QuestionResult{
			{
				Prompt: "Qual é a capital da França?", Choices: []string{"Paris", "Londres"},
				Correct: 0, Counts: []int{1, 1}, Answered: 2, AvgMs: 5500, Participants: 2,
			},
			{
				Prompt: "Qual é a capital do Canadá?", Choices: []string{"Toronto", "Ottawa"},
				Correct: 1, Counts: []int{0, 1}, Answered: 1, AvgMs: 2000, Participants: 2,
			},
		},
	}
}

func TestRender_HasAllSixBlocks(t *testing.T) {
	md := Render(sampleResult())

	required := []string{
		"# Resultado — Capitais do mundo",
		"| Quiz | `capitais.qqq.yaml` (id 4821) |",
		"| Partida | completa |",
		"| Duração | 1 min 42 s |",
		"## Configuração",
		"speedScoring=true",
		"## Ranking final",
		"| 1 | Ana | 3050 | 2/2 | 8,0 s | conectado |",
		"## Perguntas",
		"### 1. Qual é a capital da França?",
		"Resposta correta: **Paris** · Acertos: 1 de 2 (50%)",
		"**Paris** ✅",
		"## Critérios",
	}
	for _, want := range required {
		if !strings.Contains(md, want) {
			t.Fatalf("faltou %q no relatório:\n%s", want, md)
		}
	}
}

func TestRender_EscapesPipes(t *testing.T) {
	md := Render(sampleResult())
	if strings.Contains(md, "Diego | Silva") {
		t.Fatal("pipe no nome precisa ser escapado, senão a tabela quebra")
	}
	if !strings.Contains(md, `Diego \| Silva`) {
		t.Fatalf("esperava escape no nome:\n%s", md)
	}
}

func TestRender_PartialSaysInterrupted(t *testing.T) {
	res := sampleResult()
	res.Complete = false
	res.Total = 5
	res.Played = 2
	md := Render(res)
	if !strings.Contains(md, "parcial — interrompida na pergunta 2 de 5") {
		t.Fatalf("parcial precisa se identificar:\n%s", md)
	}
}

func TestFileName_UsesQuizFileAndLocalTime(t *testing.T) {
	at := time.Date(2026, 11, 3, 22, 15, 0, 0, time.Local)
	got := FileName("capitais.qqq.yaml", at, true)
	if got != "capitais.qqq.20261103-221500.md" {
		t.Fatalf("nome inesperado: %q", got)
	}
	partial := FileName("capitais.qqq.yaml", at, false)
	if partial != "capitais.qqq.20261103-221500-PARCIAL.md" {
		t.Fatalf("parcial deveria levar sufixo antes da extensão: %q", partial)
	}
}

func TestFileName_SanitizesWeirdNames(t *testing.T) {
	at := time.Date(2026, 11, 3, 22, 15, 0, 0, time.Local)
	cases := map[string]string{
		"a/b: c?.qqq.yaml": "a-b--c-.qqq.20261103-221500.md",
		".qqq.yaml":        "quiz.qqq.20261103-221500.md",
	}
	for in, want := range cases {
		if got := FileName(in, at, true); got != want {
			t.Fatalf("FileName(%q) = %q, esperava %q", in, got, want)
		}
	}
}

func TestSave_CreatesDirectoryAndAvoidsOverwrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "results")
	res := sampleResult()

	first, err := Save(dir, res)
	if err != nil {
		t.Fatalf("save falhou: %v", err)
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatalf("arquivo deveria existir: %v", err)
	}

	second, err := Save(dir, res)
	if err != nil {
		t.Fatalf("segundo save falhou: %v", err)
	}
	if first == second {
		t.Fatal("duas partidas no mesmo segundo não podem usar o mesmo arquivo")
	}
	if !strings.Contains(second, "-2.md") {
		t.Fatalf("esperava sufixo -2, veio %q", second)
	}

	third, err := Save(dir, res)
	if err != nil {
		t.Fatalf("terceiro save falhou: %v", err)
	}
	if !strings.Contains(third, "-3.md") {
		t.Fatalf("esperava sufixo -3, veio %q", third)
	}
}

func TestSave_PartialSuffixThenCollision(t *testing.T) {
	dir := t.TempDir()
	res := sampleResult()
	res.Complete = false

	first, err := Save(dir, res)
	if err != nil {
		t.Fatalf("save falhou: %v", err)
	}
	if !strings.HasSuffix(first, "-PARCIAL.md") {
		t.Fatalf("parcial deveria terminar em -PARCIAL.md: %q", first)
	}
	second, err := Save(dir, res)
	if err != nil {
		t.Fatalf("segundo save falhou: %v", err)
	}
	if !strings.HasSuffix(second, "-PARCIAL-2.md") {
		t.Fatalf("colisão deve ser resolvida depois do sufixo (D-45): %q", second)
	}
}

func TestSave_FailsWithoutPermission(t *testing.T) {
	parent := t.TempDir()
	// A file where the directory should be makes MkdirAll fail.
	blocked := filepath.Join(parent, "results")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatalf("preparar fixture: %v", err)
	}
	if _, err := Save(blocked, sampleResult()); err == nil {
		t.Fatal("esperava erro ao gravar num caminho inválido")
	}
}

func TestPercentAndSeconds(t *testing.T) {
	if got := percent(0); got != "0%" {
		t.Fatalf("percent(0) = %q", got)
	}
	if got := percent(1); got != "100%" {
		t.Fatalf("percent(1) = %q", got)
	}
	if got := percent(0.75); got != "75%" {
		t.Fatalf("percent(0.75) = %q", got)
	}
	if got := percent(0.755); got != "75,5%" {
		t.Fatalf("percent(0.755) = %q", got)
	}
	if got := seconds(5000); got != "5,0 s" {
		t.Fatalf("seconds(5000) = %q", got)
	}
	if got := seconds(0); got != "0,0 s" {
		t.Fatalf("seconds(0) = %q", got)
	}
}
