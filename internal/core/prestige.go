package core

import "math"

// Prestige constants
const (
	MinPrestigeModPoints = 1_000_000 // Minimum lifetime mod points to prestige
	PrestigePointBase    = 1_000_000 // Mod points per prestige point (base)
)

// CanPrestige checks if the player can perform a prestige reset
func CanPrestige(totalModPoints float64) bool {
	return totalModPoints >= MinPrestigeModPoints
}

// CalculatePrestigePoints calculates how many prestige points would be earned
func CalculatePrestigePoints(totalModPoints float64) float64 {
	if totalModPoints < MinPrestigeModPoints {
		return 0
	}
	// Formula: sqrt(totalModPoints / base) - diminishing returns
	return math.Floor(math.Sqrt(totalModPoints / PrestigePointBase))
}

// GetPrestigeBonus calculates the total prestige multiplier from prestige count
func GetPrestigeBonus(prestigeCount int) float64 {
	if prestigeCount == 0 {
		return 1.0
	}
	// Each prestige gives +10% base bonus, diminishing over time
	return 1.0 + float64(prestigeCount)*0.1
}

// GetPrestigeRequirementForNext calculates mod points needed for next prestige point
func GetPrestigeRequirementForNext(currentPrestigePoints float64) float64 {
	// Inverse of the formula: (points + 1)^2 * base
	nextPoints := math.Floor(currentPrestigePoints) + 1
	return nextPoints * nextPoints * PrestigePointBase
}

// PrestigeReward represents what the player gets from prestiging
type PrestigeReward struct {
	PrestigePointsEarned float64
	NewTotalPrestige     int
	NewPrestigeBonus     float64
}

// CalculatePrestigeReward calculates the full reward for prestiging
func CalculatePrestigeReward(player *PlayerState) PrestigeReward {
	pointsEarned := CalculatePrestigePoints(player.TotalModPoints)
	newTotal := player.PrestigeCount + 1

	return PrestigeReward{
		PrestigePointsEarned: pointsEarned,
		NewTotalPrestige:     newTotal,
		NewPrestigeBonus:     GetPrestigeBonus(newTotal),
	}
}

// PrestigeMilestones tracks special prestige achievements
var PrestigeMilestones = map[int]string{
	1:   "First Reinstall",
	5:   "Serial Reinstaller",
	10:  "Compulsive Resetter",
	25:  "Sisyphean Modder",
	50:  "Eternal Return",
	100: "Groundhog Day",
}

// GetPrestigeMilestone returns the milestone name if reached, empty string otherwise
func GetPrestigeMilestone(prestigeCount int) string {
	return PrestigeMilestones[prestigeCount]
}
