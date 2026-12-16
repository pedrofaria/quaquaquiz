package session

import (
	"testing"
	"time"

	"quaquaquiz/internal/quiz"
)

// ADR-0105: after the partial leaderboard, the server opens the next question
// by itself when config.leaderboardTime > 0.

func countEvents(events []Event, typ string) int {
	n := 0
	for _, ev := range events {
		if ev.Type == typ {
			n++
		}
	}
	return n
}

func withLeaderboardTime(d time.Duration) func(*quiz.Config) {
	return func(c *quiz.Config) { c.LeaderboardTime = d }
}

// closeFirst starts the match and closes question 1 early (the partial shows).
func closeFirst(t *testing.T, f *fixture) {
	t.Helper()
	f.connect(t, "Ana")
	if _, err := f.room.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	if _, err := f.room.CloseQuestion(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

func TestAutoNext_OpensNextWhenLeaderboardTimeElapses(t *testing.T) {
	f := newFixture(t, withLeaderboardTime(5*time.Second))
	closeFirst(t, f)

	f.advance(4 * time.Second)
	f.room.Tick(f.clock)
	if q, _ := f.room.CurrentQuestion(); q.Index != 0 {
		t.Fatalf("não deveria avançar antes de 5s, índice %d", q.Index)
	}

	f.advance(1 * time.Second)
	events := f.room.Tick(f.clock)
	if countEvents(events, "question") != 1 {
		t.Fatalf("esperava evento question ao fim do parcial, veio %v", events)
	}
	if q, open := f.room.CurrentQuestion(); !open || q.Index != 1 {
		t.Fatalf("esperava a segunda pergunta aberta: %+v open=%v", q, open)
	}
}

func TestAutoNext_ZeroIsManual(t *testing.T) {
	f := newFixture(t, nil)
	closeFirst(t, f)

	f.advance(time.Hour)
	if events := f.room.Tick(f.clock); len(events) != 0 {
		t.Fatalf("com leaderboardTime 0s não deve haver avanço automático: %v", events)
	}
	if q, _ := f.room.CurrentQuestion(); q.Index != 0 {
		t.Fatalf("manual: índice deveria continuar 0, veio %d", q.Index)
	}
}

func TestAutoNext_ManualNextCancelsTimer(t *testing.T) {
	f := newFixture(t, withLeaderboardTime(5*time.Second))
	closeFirst(t, f)

	f.advance(2 * time.Second)
	if _, err := f.room.Next(); err != nil {
		t.Fatalf("next manual: %v", err)
	}
	// Second question now open for 10s; the old 5s timer must not fire again.
	f.advance(4 * time.Second)
	f.room.Tick(f.clock)
	if got := countEvents(f.events, "question"); got != 2 {
		t.Fatalf("esperava 2 eventos question (inicial + manual), veio %d", got)
	}
	if q, open := f.room.CurrentQuestion(); !open || q.Index != 1 {
		t.Fatalf("segunda pergunta deveria seguir aberta: %+v open=%v", q, open)
	}
}

func TestAutoNext_NoLeaderboardMeansNoAutoAdvance(t *testing.T) {
	f := newFixture(t, func(c *quiz.Config) {
		c.LeaderboardTime = 5 * time.Second
		c.ShowLeaderboard = false
	})
	closeFirst(t, f)

	f.advance(time.Minute)
	f.room.Tick(f.clock)
	if q, _ := f.room.CurrentQuestion(); q.Index != 0 {
		t.Fatalf("sem placar não há parcial para cronometrar; índice %d", q.Index)
	}
}

func TestAutoNext_LastQuestionFinishesAndCallsHook(t *testing.T) {
	f := newFixture(t, withLeaderboardTime(3*time.Second))
	hooks := 0
	f.room.OnAutoFinish(func() { hooks++ })
	closeFirst(t, f)
	f.advance(3 * time.Second)
	f.room.Tick(f.clock) // opens question 2

	if _, err := f.room.CloseQuestion(); err != nil {
		t.Fatalf("close q2: %v", err)
	}
	f.advance(3 * time.Second)
	events := f.room.Tick(f.clock)
	if countEvents(events, "finished") != 1 {
		t.Fatalf("esperava finished após o parcial da última pergunta: %v", events)
	}
	if f.room.Status() != StatusFinished {
		t.Fatalf("status deveria ser finished, veio %s", f.room.Status())
	}
	if hooks != 1 {
		t.Fatalf("hook de finalização deveria rodar uma vez, rodou %d", hooks)
	}
}
