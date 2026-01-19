package economy

import (
	"math"
	"skyrim-idle-modder/internal/core"
)

// BaseClickValue is the base mod points per click
const BaseClickValue = 1.0

// BaseIdleRate is the base mod points per second at tier 2
const BaseIdleRate = 0.0

// CalculateUpgradeCost calculates the cost for the next level of an upgrade
func CalculateUpgradeCost(upgrade core.Upgrade, currentLevel int) float64 {
	return upgrade.BaseCost * math.Pow(upgrade.CostGrowth, float64(currentLevel))
}

// CalculateTotalUpgradeCost calculates total cost to buy N levels from current
func CalculateTotalUpgradeCost(upgrade core.Upgrade, currentLevel, levelsToBuy int) float64 {
	total := 0.0
	for i := 0; i < levelsToBuy; i++ {
		total += CalculateUpgradeCost(upgrade, currentLevel+i)
	}
	return total
}

// CalculateMaxAffordableLevels calculates how many levels can be bought with given currency
func CalculateMaxAffordableLevels(upgrade core.Upgrade, currentLevel int, currency float64) int {
	levels := 0
	remaining := currency
	for {
		cost := CalculateUpgradeCost(upgrade, currentLevel+levels)
		if cost > remaining {
			break
		}
		if upgrade.MaxLevel >= 0 && currentLevel+levels >= upgrade.MaxLevel {
			break
		}
		remaining -= cost
		levels++
	}
	return levels
}

// CalculateClickValue calculates the current value per click
func CalculateClickValue(player *core.PlayerState) float64 {
	base := BaseClickValue

	// Add flat bonuses from upgrades
	flatBonus := 0.0
	multiplier := 1.0

	for id, level := range player.Upgrades {
		upgrade, ok := core.GetUpgrade(id)
		if !ok || level == 0 {
			continue
		}
		flatBonus += upgrade.ClickBonus * float64(level)
		multiplier += upgrade.ClickMultiplier * float64(level)
	}

	// Add prestige upgrade bonuses
	for id, level := range player.PrestigeUpgrades {
		upgrade, ok := core.GetUpgrade(id)
		if !ok || level == 0 {
			continue
		}
		flatBonus += upgrade.ClickBonus * float64(level)
		multiplier += upgrade.ClickMultiplier * float64(level)
	}

	// Apply prestige bonus
	prestigeMultiplier := core.GetPrestigeBonus(player.PrestigeCount)

	return (base + flatBonus) * multiplier * prestigeMultiplier
}

// CalculateIdleRate calculates the current mod points per second
func CalculateIdleRate(player *core.PlayerState) float64 {
	// No idle income below Tier 2
	if player.CurrentTier < core.TierModManager {
		return 0
	}

	base := 2.0 // Base idle rate at tier 2

	// Add flat bonuses from upgrades
	flatBonus := 0.0
	multiplier := 1.0

	for id, level := range player.Upgrades {
		upgrade, ok := core.GetUpgrade(id)
		if !ok || level == 0 {
			continue
		}
		flatBonus += upgrade.IdleBonus * float64(level)
		multiplier += upgrade.IdleMultiplier * float64(level)
	}

	// Add prestige upgrade bonuses
	for id, level := range player.PrestigeUpgrades {
		upgrade, ok := core.GetUpgrade(id)
		if !ok || level == 0 {
			continue
		}
		flatBonus += upgrade.IdleBonus * float64(level)
		multiplier += upgrade.IdleMultiplier * float64(level)
	}

	// Tier bonuses
	tierMultiplier := 1.0 + float64(player.CurrentTier)*0.25

	// Stability affects idle income
	stabilityMultiplier := player.Stability / 100.0

	// Prestige bonus
	prestigeMultiplier := core.GetPrestigeBonus(player.PrestigeCount)

	return (base + flatBonus) * multiplier * tierMultiplier * stabilityMultiplier * prestigeMultiplier
}

// CalculateStability calculates the current stability value
func CalculateStability(player *core.PlayerState) float64 {
	base := 100.0

	// Reduce stability based on mods installed (diminishing)
	modPenalty := math.Log10(float64(player.ModsInstalled)+1) * 5

	// Add stability from upgrades
	stabilityBonus := 0.0
	for id, level := range player.Upgrades {
		upgrade, ok := core.GetUpgrade(id)
		if !ok || level == 0 {
			continue
		}
		stabilityBonus += upgrade.StabilityBonus * float64(level)
	}

	// Add prestige stability bonuses
	for id, level := range player.PrestigeUpgrades {
		upgrade, ok := core.GetUpgrade(id)
		if !ok || level == 0 {
			continue
		}
		stabilityBonus += upgrade.StabilityBonus * float64(level)
	}

	stability := base - modPenalty + stabilityBonus

	// Clamp between 0 and 100
	if stability > 100 {
		stability = 100
	}
	if stability < 0 {
		stability = 0
	}

	return stability
}

// FormatNumber formats a large number for display
func FormatNumber(n float64) string {
	if n < 1000 {
		return formatWithDecimals(n, 1)
	}
	if n < 1_000_000 {
		return formatWithDecimals(n/1000, 2) + "K"
	}
	if n < 1_000_000_000 {
		return formatWithDecimals(n/1_000_000, 2) + "M"
	}
	if n < 1_000_000_000_000 {
		return formatWithDecimals(n/1_000_000_000, 2) + "B"
	}
	return formatWithDecimals(n/1_000_000_000_000, 2) + "T"
}

func formatWithDecimals(n float64, decimals int) string {
	format := "%." + string(rune('0'+decimals)) + "f"
	return removeTrailingZeros(sprintf(format, n))
}

func sprintf(format string, n float64) string {
	// Simple implementation without fmt to avoid import
	switch format {
	case "%.1f":
		whole := int(n)
		frac := int((n - float64(whole)) * 10)
		if frac < 0 {
			frac = -frac
		}
		return itoa(whole) + "." + itoa(frac)
	case "%.2f":
		whole := int(n)
		frac := int((n - float64(whole)) * 100)
		if frac < 0 {
			frac = -frac
		}
		fracStr := itoa(frac)
		if len(fracStr) == 1 {
			fracStr = "0" + fracStr
		}
		return itoa(whole) + "." + fracStr
	}
	return itoa(int(n))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	negative := n < 0
	if negative {
		n = -n
	}
	result := ""
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	if negative {
		result = "-" + result
	}
	return result
}

func removeTrailingZeros(s string) string {
	// Find decimal point
	dotIndex := -1
	for i, c := range s {
		if c == '.' {
			dotIndex = i
			break
		}
	}
	if dotIndex == -1 {
		return s
	}

	// Remove trailing zeros after decimal
	end := len(s)
	for end > dotIndex+1 && s[end-1] == '0' {
		end--
	}
	// Remove decimal point if no decimals left
	if end == dotIndex+1 {
		end = dotIndex
	}
	return s[:end]
}
