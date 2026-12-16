package quiz

import (
	"strings"
	"testing"
	"time"
)

// leaderboardTime is ADR-0105: 0s means manual, a positive duration means the
// next question opens by itself after the partial leaderboard.

func TestLeaderboardTime_DefaultsToManual(t *testing.T) {
	q, errs := parse(t, "name: X\nquestions:\n  - prompt: P?\n    correct: 0\n    choices: [a, b]\n")
	if len(errs) != 0 {
		t.Fatalf("erros inesperados: %v", errs)
	}
	if q.Config.LeaderboardTime != 0 {
		t.Fatalf("padrão deveria ser 0s (manual), veio %v", q.Config.LeaderboardTime)
	}
}

func TestLeaderboardTime_ParsesDuration(t *testing.T) {
	for raw, want := range map[string]time.Duration{"8s": 8 * time.Second, "0s": 0, "1m": time.Minute} {
		src := "name: X\nconfig:\n  leaderboardTime: " + raw + "\nquestions:\n  - prompt: P?\n    correct: 0\n    choices: [a, b]\n"
		q, errs := parse(t, src)
		if len(errs) != 0 {
			t.Fatalf("%s: erros inesperados: %v", raw, errs)
		}
		if q.Config.LeaderboardTime != want {
			t.Fatalf("%s: veio %v, queria %v", raw, q.Config.LeaderboardTime, want)
		}
	}
}

func TestLeaderboardTime_RejectsInvalid(t *testing.T) {
	cases := []string{`leaderboardTime: "8"`, `leaderboardTime: abc`, `leaderboardTime: -1s`, `leaderboardTime: 1500ms`}
	for _, line := range cases {
		src := "name: X\nconfig:\n  " + line + "\nquestions:\n  - prompt: P?\n    correct: 0\n    choices: [a, b]\n"
		_, errs := parse(t, src)
		mustFailWith(t, errs, "config.leaderboardTime")
	}
}

func TestLeaderboardTime_RoundTripsAndStaysOutWhenZero(t *testing.T) {
	src := "name: X\nconfig:\n  leaderboardTime: 8s\nquestions:\n  - prompt: P?\n    correct: 0\n    choices: [a, b]\n"
	q, errs := parse(t, src)
	if len(errs) != 0 {
		t.Fatalf("erros: %v", errs)
	}
	out, err := q.Write()
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	if !strings.Contains(string(out), "leaderboardTime: 8s") {
		t.Fatalf("round-trip perdeu leaderboardTime:\n%s", out)
	}

	zero, _ := parse(t, "name: X\nquestions:\n  - prompt: P?\n    correct: 0\n    choices: [a, b]\n")
	outZero, _ := zero.Write()
	if strings.Contains(string(outZero), "leaderboardTime") {
		t.Fatalf("valor padrão não deveria aparecer no arquivo gravado:\n%s", outZero)
	}
}
