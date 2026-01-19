package economy

import (
	"skyrim-idle-modder/internal/core"
)

// Calculator handles all economic calculations for the game
type Calculator struct{}

// NewCalculator creates a new calculator
func NewCalculator() *Calculator {
	return &Calculator{}
}

// ProcessClick handles a click action and returns the mod points earned
func (c *Calculator) ProcessClick(player *core.PlayerState) float64 {
	clickValue := CalculateClickValue(player)
	player.Earn(clickValue)
	player.TotalClicks++
	return clickValue
}

// ProcessTick handles idle income for a game tick
func (c *Calculator) ProcessTick(player *core.PlayerState, deltaSeconds float64) float64 {
	idleRate := CalculateIdleRate(player)
	earned := idleRate * deltaSeconds

	if earned > 0 {
		player.Earn(earned)
	}

	// Update hours modding
	player.HoursModding += deltaSeconds / 3600.0

	// Update stability
	player.Stability = CalculateStability(player)

	return earned
}

// CanBuyUpgrade checks if the player can purchase an upgrade
func (c *Calculator) CanBuyUpgrade(player *core.PlayerState, upgradeID core.UpgradeID) bool {
	upgrade, ok := core.GetUpgrade(upgradeID)
	if !ok {
		return false
	}

	// Check tier requirement
	if player.CurrentTier < upgrade.RequiredTier {
		return false
	}

	// Check max level
	currentLevel := player.GetUpgradeLevel(upgradeID)
	if upgrade.MaxLevel >= 0 && currentLevel >= upgrade.MaxLevel {
		return false
	}

	// Check cost
	cost := CalculateUpgradeCost(upgrade, currentLevel)
	if upgrade.IsPrestige {
		return player.CanAffordPrestige(cost)
	}
	return player.CanAfford(cost)
}

// BuyUpgrade attempts to purchase an upgrade
func (c *Calculator) BuyUpgrade(player *core.PlayerState, upgradeID core.UpgradeID) bool {
	if !c.CanBuyUpgrade(player, upgradeID) {
		return false
	}

	upgrade, _ := core.GetUpgrade(upgradeID)
	currentLevel := player.GetUpgradeLevel(upgradeID)
	cost := CalculateUpgradeCost(upgrade, currentLevel)

	if upgrade.IsPrestige {
		if !player.SpendPrestige(cost) {
			return false
		}
		player.PrestigeUpgrades[upgradeID]++
	} else {
		if !player.Spend(cost) {
			return false
		}
		player.Upgrades[upgradeID]++
	}

	return true
}

// BuyMaxUpgrade buys as many levels of an upgrade as possible
func (c *Calculator) BuyMaxUpgrade(player *core.PlayerState, upgradeID core.UpgradeID) int {
	upgrade, ok := core.GetUpgrade(upgradeID)
	if !ok {
		return 0
	}

	// Check tier requirement
	if player.CurrentTier < upgrade.RequiredTier {
		return 0
	}

	currentLevel := player.GetUpgradeLevel(upgradeID)
	var currency float64
	if upgrade.IsPrestige {
		currency = player.PrestigePoints
	} else {
		currency = player.ModPoints
	}

	levelsToBuy := CalculateMaxAffordableLevels(upgrade, currentLevel, currency)

	// Apply max level cap
	if upgrade.MaxLevel >= 0 {
		maxBuyable := upgrade.MaxLevel - currentLevel
		if levelsToBuy > maxBuyable {
			levelsToBuy = maxBuyable
		}
	}

	// Buy the levels
	for i := 0; i < levelsToBuy; i++ {
		c.BuyUpgrade(player, upgradeID)
	}

	return levelsToBuy
}

// CanUnlockNextTier checks if the player can unlock the next progression tier
func (c *Calculator) CanUnlockNextTier(player *core.PlayerState) bool {
	nextTier, ok := core.GetNextTier(player.CurrentTier)
	if !ok {
		return false
	}
	return player.TotalModPoints >= nextTier.Cost
}

// UnlockNextTier attempts to unlock the next tier
func (c *Calculator) UnlockNextTier(player *core.PlayerState) bool {
	if !c.CanUnlockNextTier(player) {
		return false
	}
	player.CurrentTier++
	return true
}

// CanPrestige checks if the player can prestige
func (c *Calculator) CanPrestige(player *core.PlayerState) bool {
	return core.CanPrestige(player.TotalModPoints)
}

// Prestige performs a prestige reset
func (c *Calculator) Prestige(player *core.PlayerState) core.PrestigeReward {
	if !c.CanPrestige(player) {
		return core.PrestigeReward{}
	}

	reward := core.CalculatePrestigeReward(player)
	player.ResetForPrestige(reward.PrestigePointsEarned)

	return reward
}

// GetClickValue returns the current click value for display
func (c *Calculator) GetClickValue(player *core.PlayerState) float64 {
	return CalculateClickValue(player)
}

// GetIdleRate returns the current idle rate for display
func (c *Calculator) GetIdleRate(player *core.PlayerState) float64 {
	return CalculateIdleRate(player)
}

// GetUpgradeCost returns the cost of the next level of an upgrade
func (c *Calculator) GetUpgradeCost(player *core.PlayerState, upgradeID core.UpgradeID) float64 {
	upgrade, ok := core.GetUpgrade(upgradeID)
	if !ok {
		return 0
	}
	currentLevel := player.GetUpgradeLevel(upgradeID)
	return CalculateUpgradeCost(upgrade, currentLevel)
}
