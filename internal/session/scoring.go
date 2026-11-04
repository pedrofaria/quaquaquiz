package session

import (
	"math"
	"time"
)

// BasePoints is the fixed value per question (specs/21 V-05: no `points` in the
// YAML for v0).
const BasePoints = 1000

// MaxStreakBonus caps the streak bonus at +300 (specs/07 §2).
const MaxStreakBonus = 300

// ScoreInput is everything needed to score one answer. Pure input, no clock.
type ScoreInput struct {
	IsCorrect     bool
	BasePoints    int
	ElapsedMs     int64
	TimeLimitMs   int64
	CurrentStreak int
	SpeedScoring  bool
}

// ScoreResult is the outcome of scoring one answer.
type ScoreResult struct {
	Points      int
	StreakAfter int
	SpeedFactor float64
	StreakBonus int
}

// ComputeScore implements the formula of specs/07 §2 exactly. This function is
// the single source of truth for points; nothing else in the codebase may
// calculate scores.
func ComputeScore(in ScoreInput) ScoreResult {
	streakBefore := in.CurrentStreak
	if streakBefore < 0 {
		streakBefore = 0
	}
	base := in.BasePoints
	if base < 0 {
		base = 0
	}

	if !in.IsCorrect {
		return ScoreResult{Points: 0, StreakAfter: 0, SpeedFactor: 1, StreakBonus: 0}
	}

	limit := in.TimeLimitMs
	if limit < 0 {
		limit = 0
	}
	elapsed := in.ElapsedMs
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed > limit {
		elapsed = limit
	}

	ratio := 1.0
	if limit > 0 {
		ratio = float64(elapsed) / float64(limit)
	}

	factor := 1.0
	if in.SpeedScoring {
		factor = 1 - 0.5*ratio
	}

	streakAfter := streakBefore + 1
	bonus := min(streakAfter-1, 3) * 100
	if bonus > MaxStreakBonus {
		bonus = MaxStreakBonus
	}

	points := 0
	if base > 0 {
		points = roundHalfUp(float64(base)*factor) + bonus
	}
	return ScoreResult{Points: points, StreakAfter: streakAfter, SpeedFactor: factor, StreakBonus: bonus}
}

// roundHalfUp rounds like the spec table (937.55 -> 938).
func roundHalfUp(v float64) int { return int(math.Floor(v + 0.5)) }

// IsCorrect reports whether the selected choice index is the right answer.
func IsCorrect(choiceIndex, correctIndex int) bool { return choiceIndex == correctIndex }

// TimeLimitMs converts the quiz question time to milliseconds for the formula.
func TimeLimitMs(d time.Duration) int64 { return d.Milliseconds() }
