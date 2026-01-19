package core

// ProgressionTier represents the player's current progression level
type ProgressionTier int

const (
	TierManualInstallation ProgressionTier = iota // Click only
	TierModManager                                // Unlocks auto-install
	TierAdvancedTools                             // LOOT, profiles
	TierScriptExtender                            // SKSE tier
	TierGraphicsENB                               // High-end visuals
	TierPerfectLoadOrder                          // Endgame achievement
)

// TierInfo contains information about a progression tier
type TierInfo struct {
	Tier        ProgressionTier
	Name        string
	Description string
	Cost        float64 // Total mod points required to unlock
	Unlocks     []string
}

// TierData contains all tier definitions
var TierData = []TierInfo{
	{
		Tier:        TierManualInstallation,
		Name:        "Manual Installation",
		Description: "Drag and drop mods into Data folder like a true nord",
		Cost:        0,
		Unlocks:     []string{"Basic clicking"},
	},
	{
		Tier:        TierModManager,
		Name:        "Mod Manager",
		Description: "Finally using proper tools",
		Cost:        25,
		Unlocks:     []string{"Auto-install", "Idle income"},
	},
	{
		Tier:        TierAdvancedTools,
		Name:        "Advanced Tools",
		Description: "LOOT, sorting, profiles - the works",
		Cost:        1_000,
		Unlocks:     []string{"LOOT integration", "Multiple profiles", "Better idle rates"},
	},
	{
		Tier:        TierScriptExtender,
		Name:        "Script Extender",
		Description: "SKSE unlocked - now the real modding begins",
		Cost:        50_000,
		Unlocks:     []string{"Script mods", "SkyUI", "Advanced upgrades"},
	},
	{
		Tier:        TierGraphicsENB,
		Name:        "Graphics & ENB",
		Description: "Photorealistic sweetrolls incoming",
		Cost:        1_000_000,
		Unlocks:     []string{"ENB presets", "4K textures", "Maximum visual upgrades"},
	},
	{
		Tier:        TierPerfectLoadOrder,
		Name:        "Perfect Load Order",
		Description: "The legendary state - stable with 1000+ mods",
		Cost:        10_000_000,
		Unlocks:     []string{"Perfect stability", "Prestige bonuses", "Eternal bragging rights"},
	},
}

// GetTierInfo returns the info for a given tier
func GetTierInfo(tier ProgressionTier) TierInfo {
	if int(tier) < len(TierData) {
		return TierData[tier]
	}
	return TierData[len(TierData)-1]
}

// GetNextTier returns the next tier if available
func GetNextTier(current ProgressionTier) (TierInfo, bool) {
	next := int(current) + 1
	if next < len(TierData) {
		return TierData[next], true
	}
	return TierInfo{}, false
}

// CanUnlockTier checks if the player can unlock a specific tier
func CanUnlockTier(totalModPoints float64, targetTier ProgressionTier) bool {
	if int(targetTier) >= len(TierData) {
		return false
	}
	return totalModPoints >= TierData[targetTier].Cost
}
