package session

import (
	"math"
	"testing"
)

// The 15 cases of specs/07 §4, written exactly as the spec table.
func TestScoreTable(t *testing.T) {
	const T = 20_000
	cases := []struct {
		n         int
		correct   bool
		base      int
		elapsed   int64
		streak    int
		speed     bool
		wantPts   int
		wantAfter int
	}{
		{1, true, 1000, 0, 0, true, 1000, 1},
		{2, true, 1000, 5_000, 0, true, 875, 1},
		{3, true, 1000, 10_000, 0, true, 750, 1},
		{4, true, 1000, 15_000, 0, true, 625, 1},
		{5, true, 1000, 20_000, 0, true, 500, 1},
		{6, true, 1000, 25_000, 0, true, 500, 1},
		{7, true, 1000, 0, 1, true, 1100, 2},
		{8, true, 1000, 0, 2, true, 1200, 3},
		{9, true, 1000, 0, 3, true, 1300, 4},
		{10, true, 1000, 0, 7, true, 1300, 8},
		{11, false, 1000, 3_000, 4, true, 0, 0},
		{12, true, 1000, 19_999, 0, false, 1000, 1},
		{13, true, 500, 10_000, 0, true, 375, 1},
		{14, true, 2000, 15_000, 0, true, 1250, 1},
		{15, true, 1000, 2_498, 0, true, 938, 1},
	}

	for _, tc := range cases {
		got := ComputeScore(ScoreInput{
			IsCorrect:     tc.correct,
			BasePoints:    tc.base,
			ElapsedMs:     tc.elapsed,
			TimeLimitMs:   T,
			CurrentStreak: tc.streak,
			SpeedScoring:  tc.speed,
		})
		if got.Points != tc.wantPts || got.StreakAfter != tc.wantAfter {
			t.Fatalf("case %d: points=%d streak=%d, esperava %d/%d",
				tc.n, got.Points, got.StreakAfter, tc.wantPts, tc.wantAfter)
		}
	}
}

func TestScoreEdgeCases(t *testing.T) {
	// Zero-point question (poll): scores 0 but the streak still grows.
	got := ComputeScore(ScoreInput{IsCorrect: true, BasePoints: 0, ElapsedMs: 0,
		TimeLimitMs: 20_000, CurrentStreak: 2, SpeedScoring: true})
	if got.Points != 0 || got.StreakAfter != 3 {
		t.Fatalf("enquete: esperava 0 pontos e streak 3, veio %+v", got)
	}

	// No time limit means the worst case (factor 0.5).
	got = ComputeScore(ScoreInput{IsCorrect: true, BasePoints: 1000, ElapsedMs: 500,
		TimeLimitMs: 0, SpeedScoring: true})
	if got.Points != 500 {
		t.Fatalf("sem limite: esperava 500, veio %d", got.Points)
	}

	// Negative elapsed counts as zero.
	got = ComputeScore(ScoreInput{IsCorrect: true, BasePoints: 1000, ElapsedMs: -50,
		TimeLimitMs: 20_000, SpeedScoring: true})
	if got.Points != 1000 {
		t.Fatalf("elapsed negativo: esperava 1000, veio %d", got.Points)
	}

	// Negative streak counts as zero.
	got = ComputeScore(ScoreInput{IsCorrect: true, BasePoints: 1000, ElapsedMs: 0,
		TimeLimitMs: 20_000, CurrentStreak: -5, SpeedScoring: true})
	if got.StreakAfter != 1 || got.Points != 1000 {
		t.Fatalf("streak negativo: veio %+v", got)
	}

	// A wrong answer always scores 0 and resets the streak.
	got = ComputeScore(ScoreInput{IsCorrect: false, BasePoints: 2000, ElapsedMs: 0,
		TimeLimitMs: 20_000, CurrentStreak: 9, SpeedScoring: false})
	if got.Points != 0 || got.StreakAfter != 0 {
		t.Fatalf("erro: veio %+v", got)
	}
}

// Property checks from specs/07 §7 (SC-2, SC-3, SC-4, SC-5).
func TestScoreProperties(t *testing.T) {
	for i := 0; i < 1000; i++ {
		in := ScoreInput{
			IsCorrect:     i%3 != 0,
			BasePoints:    (i * 37) % 2001,
			ElapsedMs:     int64((i * 911) % 30_000),
			TimeLimitMs:   5_000 + int64((i*13)%115_000),
			CurrentStreak: i % 11,
			SpeedScoring:  i%2 == 0,
		}
		out := ComputeScore(in)

		if out.Points < 0 {
			t.Fatalf("SC-2 failed for %+v: points=%d", in, out.Points)
		}
		if out.Points > in.BasePoints+MaxStreakBonus {
			t.Fatalf("SC-3 failed for %+v: points=%d", in, out.Points)
		}
		if !in.IsCorrect && out.Points != 0 {
			t.Fatalf("SC-1 failed for %+v: points=%d", in, out.Points)
		}

		// SC-4: more elapsed time never scores more (same other inputs).
		slower := in
		slower.ElapsedMs = in.ElapsedMs + 1_000
		if ComputeScore(slower).Points > out.Points {
			t.Fatalf("SC-4 failed: slower answer scored more (%+v)", in)
		}

		// SC-5: determinism.
		if ComputeScore(in) != out {
			t.Fatalf("SC-5 failed: non deterministic for %+v", in)
		}
	}
}

func TestRoundHalfUp(t *testing.T) {
	cases := map[float64]int{937.5: 938, 937.55: 938, 1000: 1000, 0.5: 1, 0.49: 0}
	for in, want := range cases {
		if got := roundHalfUp(in); got != want {
			t.Fatalf("roundHalfUp(%v) = %d, esperava %d", in, got, want)
		}
	}
	_ = math.Abs
}
