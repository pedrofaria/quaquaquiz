// Package result renders the Markdown report written when a game ends.
//
// The layout is normative: specs/19 §3.1. The file is written once and never
// rewritten (G-07), so the bytes here are the archive of the game.
package result

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"quaquaquiz/internal/session"
)

// DirName is where reports live, next to the binary (specs/19 §3).
const DirName = "results"

// PartialSuffix marks an interrupted game in the file name (C-29).
const PartialSuffix = "-PARCIAL"

// FileName builds `results/<quiz>.qqq.YYYYMMDD-HHIISS[-PARCIAL].md`.
// The quiz part comes from the .qqq.yaml file name, not from the title (C-23).
func FileName(quizFile string, at time.Time, complete bool) string {
	base := strings.TrimSuffix(quizFile, ".qqq.yaml")
	base = strings.TrimSuffix(base, filepath.Ext(base))
	base = sanitize(base)
	suffix := ""
	if !complete {
		suffix = PartialSuffix
	}
	return fmt.Sprintf("%s.qqq.%s%s.md", base, at.Format("20060102-150405"), suffix)
}

// sanitize keeps the name usable on any filesystem (D-34).
func sanitize(name string) string {
	replacer := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "-", "?", "-",
		"\"", "-", "<", "-", ">", "-", "|", "-", "\n", "-", "\r", "-", "\t", "-",
	)
	clean := strings.TrimSpace(replacer.Replace(name))
	clean = strings.ReplaceAll(clean, " ", "-")
	if clean == "" {
		clean = "quiz"
	}
	return clean
}

// Render produces the Markdown report.
func Render(res session.Result) string {
	var b strings.Builder

	fmt.Fprintf(&b, "# Resultado — %s\n\n", res.QuizName)

	status := "completa"
	if !res.Complete {
		interrupted := res.Played
		if interrupted < 1 {
			interrupted = 1
		}
		status = fmt.Sprintf("parcial — interrompida na pergunta %d de %d", interrupted, res.Total)
	}

	b.WriteString("| Campo | Valor |\n|---|---|\n")
	fmt.Fprintf(&b, "| Quiz | `%s` (id %d) |\n", res.File, res.QuizID)
	fmt.Fprintf(&b, "| Partida | %s |\n", status)
	fmt.Fprintf(&b, "| Início | %s |\n", res.StartedAt.Format("02/01/2006 15:04:05"))
	fmt.Fprintf(&b, "| Fim | %s |\n", res.EndedAt.Format("02/01/2006 15:04:05"))
	fmt.Fprintf(&b, "| Duração | %s |\n", duration(res.EndedAt.Sub(res.StartedAt)))
	fmt.Fprintf(&b, "| Jogadores | %d |\n", len(res.Participants))
	fmt.Fprintf(&b, "| Perguntas | %d |\n\n", res.Total)

	b.WriteString("## Configuração\n\n")
	fmt.Fprintf(&b, "`speedScoring=%t` · `questionTime=%s` · `randomizeQuestions=%t` · "+
		"`randomizeChoices=%t` · `showLeaderboard=%t` · `allowLateJoin=%t` · `lockOnFirstTap=%t`\n\n",
		res.Config.SpeedScoring, res.Config.QuestionTime, res.Config.RandomizeQuestions,
		res.Config.RandomizeChoices, res.Config.ShowLeaderboard, res.Config.AllowLateJoin,
		res.Config.LockOnFirstTap)

	b.WriteString("## Ranking final\n\n")
	b.WriteString("| # | Jogador | Pontos | Acertos | Tempo (acertos) | Estado |\n")
	b.WriteString("|---|---|---:|---:|---:|---|\n")
	for _, row := range res.Ranking {
		var p session.ParticipantResult
		for _, candidate := range res.Participants {
			if candidate.Name == row.Name {
				p = candidate
				break
			}
		}
		elapsed := "—"
		if p.TotalMs > 0 {
			elapsed = seconds(p.TotalMs)
		}
		fmt.Fprintf(&b, "| %d | %s | %d | %d/%d | %s | %s |\n",
			row.Rank, escape(row.Name), row.Score, p.Correct, res.Total, elapsed, row.State)
	}

	if len(res.Questions) > 0 {
		b.WriteString("\n## Perguntas\n")
		for i, q := range res.Questions {
			fmt.Fprintf(&b, "\n### %d. %s\n\n", i+1, escape(q.Prompt))
			correctText := "—"
			if q.Correct >= 0 && q.Correct < len(q.Choices) {
				correctText = q.Choices[q.Correct]
			}
			answered := q.Answered
			rate := 0.0
			if answered > 0 {
				rate = float64(q.Counts[q.Correct]) / float64(answered)
			}
			avg := "—"
			if answered > 0 {
				avg = seconds(q.AvgMs)
			}
			fmt.Fprintf(&b, "Resposta correta: **%s** · Acertos: %d de %d (%s) · Tempo médio: %s\n\n",
				escape(correctText), q.Counts[q.Correct], answered, percent(rate), avg)

			b.WriteString("| Alternativa | Escolhas | % |\n|---|---:|---:|\n")
			for idx, text := range q.Choices {
				count := 0
				if idx < len(q.Counts) {
					count = q.Counts[idx]
				}
				share := 0.0
				if answered > 0 {
					share = float64(count) / float64(answered)
				}
				label := escape(text)
				if idx == q.Correct {
					label = "**" + label + "** ✅"
				}
				fmt.Fprintf(&b, "| %s | %d | %s |\n", label, count, percent(share))
			}
		}
	}

	b.WriteString("\n## Critérios\n\n")
	b.WriteString("Ranking por **pontos** (desc), desempate por **tempo somado das respostas " +
		"corretas** (asc), depois por **ordem de entrada** na sala. Acerto vale " +
		"`1000 × (1 − 0,5 × tempo/limite)` + bônus de sequência (até +300); erro vale 0.\n")
	return b.String()
}

// Save writes the report into dir and returns the path, adding -2, -3… when a
// file with the same name exists (D-37/D-45).
func Save(dir string, res session.Result) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("criar %s: %w", dir, err)
	}
	name := FileName(res.File, res.EndedAt, res.Complete)
	path := filepath.Join(dir, name)
	for i := 2; i < 100; i++ {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			break
		}
		path = filepath.Join(dir, withSuffix(name, fmt.Sprintf("-%d", i)))
	}
	if err := os.WriteFile(path, []byte(Render(res)), 0o644); err != nil {
		return "", fmt.Errorf("gravar %s: %w", path, err)
	}
	return path, nil
}

// withSuffix inserts "-2" before ".md".
func withSuffix(name, suffix string) string {
	ext := filepath.Ext(name)
	return strings.TrimSuffix(name, ext) + suffix + ext
}

func escape(s string) string {
	return strings.ReplaceAll(s, "|", "\\|")
}

func duration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	minutes := int(d.Minutes())
	secs := int(d.Seconds()) % 60
	if minutes == 0 {
		return fmt.Sprintf("%d s", secs)
	}
	return fmt.Sprintf("%d min %d s", minutes, secs)
}

func seconds(ms int64) string {
	value := float64(ms) / 1000
	if value == float64(int64(value)) {
		return fmt.Sprintf("%.0f,0 s", value)
	}
	return strings.ReplaceAll(fmt.Sprintf("%.1f", value), ".", ",") + " s"
}

// percent formats a share with one decimal only when needed (G-04).
func percent(v float64) string {
	if v <= 0 {
		return "0%"
	}
	if v >= 1 {
		return "100%"
	}
	hundred := v * 100
	if hundred == float64(int(hundred)) {
		return fmt.Sprintf("%.0f%%", hundred)
	}
	return strings.ReplaceAll(fmt.Sprintf("%.1f", hundred), ".", ",") + "%"
}
