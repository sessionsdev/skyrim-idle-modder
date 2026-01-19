package economy

import (
	"skyrim-idle-modder/internal/core"
	"time"
)

// OfflineProgress constants
const (
	OfflineEfficiency   = 0.5       // 50% efficiency when offline
	MaxOfflineHours     = 24        // Maximum hours of offline progress
	MaxOfflineSeconds   = MaxOfflineHours * 3600
)

// OfflineResult contains the results of offline progress calculation
type OfflineResult struct {
	TimeAway      time.Duration
	ModPointsEarned float64
	EffectiveTime time.Duration // Time after efficiency applied
	WasCapped     bool          // Whether max offline time was hit
}

// CalculateOfflineProgress calculates earnings while the player was away
func CalculateOfflineProgress(player *core.PlayerState) OfflineResult {
	now := time.Now()
	timeAway := now.Sub(player.LastPlayTime)

	// No offline progress if very little time passed
	if timeAway < time.Second {
		return OfflineResult{}
	}

	// Cap offline time
	awaySeconds := timeAway.Seconds()
	wasCapped := awaySeconds > MaxOfflineSeconds
	if wasCapped {
		awaySeconds = MaxOfflineSeconds
	}

	// Apply efficiency
	effectiveSeconds := awaySeconds * OfflineEfficiency

	// Calculate idle rate (using current state)
	idleRate := CalculateIdleRate(player)

	// Calculate earnings
	earned := idleRate * effectiveSeconds

	return OfflineResult{
		TimeAway:        timeAway,
		ModPointsEarned: earned,
		EffectiveTime:   time.Duration(effectiveSeconds) * time.Second,
		WasCapped:       wasCapped,
	}
}

// ApplyOfflineProgress applies the offline progress to the player
func ApplyOfflineProgress(player *core.PlayerState, result OfflineResult) {
	if result.ModPointsEarned > 0 {
		player.Earn(result.ModPointsEarned)
	}
	// Update hours modding
	player.HoursModding += result.TimeAway.Hours()
}

// FormatOfflineTime formats the offline duration for display
func FormatOfflineTime(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	if hours > 0 {
		return itoa(hours) + "h " + itoa(minutes) + "m"
	}
	if minutes > 0 {
		return itoa(minutes) + "m"
	}
	return "< 1m"
}
