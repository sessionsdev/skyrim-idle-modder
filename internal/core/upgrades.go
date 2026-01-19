package core

// UpgradeID uniquely identifies an upgrade
type UpgradeID string

const (
	// Click upgrades
	UpgradeBetterMouse      UpgradeID = "better_mouse"
	UpgradeDoubleClick      UpgradeID = "double_click"
	UpgradeTripleClick      UpgradeID = "triple_click"
	UpgradeAutoClicker      UpgradeID = "auto_clicker"
	UpgradeMechanicalKeyboard UpgradeID = "mechanical_keyboard"

	// Idle upgrades
	UpgradeNexusPremium     UpgradeID = "nexus_premium"
	UpgradeVortexIntegration UpgradeID = "vortex_integration"
	UpgradeMO2Setup         UpgradeID = "mo2_setup"
	UpgradeLOOTAutosort     UpgradeID = "loot_autosort"
	UpgradeScriptMerger     UpgradeID = "script_merger"

	// SKSE upgrades
	UpgradeSKSEBasic        UpgradeID = "skse_basic"
	UpgradeSkyUI            UpgradeID = "skyui"
	UpgradeRaceMenu         UpgradeID = "racemenu"
	UpgradeMCM              UpgradeID = "mcm"

	// Graphics upgrades
	UpgradeENBSeries        UpgradeID = "enb_series"
	UpgradeTexture2K        UpgradeID = "texture_2k"
	UpgradeTexture4K        UpgradeID = "texture_4k"
	UpgradeTexture8K        UpgradeID = "texture_8k"
	UpgradeParallaxMaps     UpgradeID = "parallax_maps"

	// Stability upgrades
	UpgradeCrashFixes       UpgradeID = "crash_fixes"
	UpgradeSSEEngine        UpgradeID = "sse_engine"
	UpgradeMemoryPatch      UpgradeID = "memory_patch"
	UpgradeBugFixes         UpgradeID = "bug_fixes"

	// Prestige upgrades
	UpgradePrestigeClick    UpgradeID = "prestige_click"
	UpgradePrestigeIdle     UpgradeID = "prestige_idle"
	UpgradePrestigeStability UpgradeID = "prestige_stability"
)

// UpgradeCategory groups related upgrades
type UpgradeCategory string

const (
	CategoryClick     UpgradeCategory = "Click Power"
	CategoryIdle      UpgradeCategory = "Idle Income"
	CategorySKSE      UpgradeCategory = "Script Extender"
	CategoryGraphics  UpgradeCategory = "Graphics"
	CategoryStability UpgradeCategory = "Stability"
	CategoryPrestige  UpgradeCategory = "Prestige"
)

// Upgrade defines a purchasable upgrade
type Upgrade struct {
	ID              UpgradeID
	Name            string
	Description     string
	Category        UpgradeCategory
	BaseCost        float64
	CostGrowth      float64         // Multiplier per level (e.g., 1.15 = 15% increase)
	MaxLevel        int             // -1 for infinite
	ClickBonus      float64         // Added to click value per level
	ClickMultiplier float64         // Multiplied to click value per level
	IdleBonus       float64         // Added to idle income per level
	IdleMultiplier  float64         // Multiplied to idle income per level
	StabilityBonus  float64         // Added to stability per level
	RequiredTier    ProgressionTier
	IsPrestige      bool            // Requires prestige points instead of mod points
}

// AllUpgrades contains all upgrade definitions
var AllUpgrades = map[UpgradeID]Upgrade{
	// Click upgrades (Tier 0+)
	UpgradeBetterMouse: {
		ID:           UpgradeBetterMouse,
		Name:         "Better Gaming Mouse",
		Description:  "RGB increases clicking power by 20%",
		Category:     CategoryClick,
		BaseCost:     10,
		CostGrowth:   1.15,
		MaxLevel:     -1,
		ClickBonus:   1,
		RequiredTier: TierManualInstallation,
	},
	UpgradeDoubleClick: {
		ID:              UpgradeDoubleClick,
		Name:            "Double Click",
		Description:     "Each click counts twice!",
		Category:        CategoryClick,
		BaseCost:        100,
		CostGrowth:      1.5,
		MaxLevel:        10,
		ClickMultiplier: 0.1, // +10% per level
		RequiredTier:    TierManualInstallation,
	},
	UpgradeMechanicalKeyboard: {
		ID:           UpgradeMechanicalKeyboard,
		Name:         "Mechanical Keyboard",
		Description:  "Clicky sounds = more mods installed",
		Category:     CategoryClick,
		BaseCost:     500,
		CostGrowth:   1.2,
		MaxLevel:     -1,
		ClickBonus:   5,
		RequiredTier: TierManualInstallation,
	},

	// Idle upgrades (Tier 1+)
	UpgradeNexusPremium: {
		ID:           UpgradeNexusPremium,
		Name:         "Nexus Premium",
		Description:  "Uncapped download speeds!",
		Category:     CategoryIdle,
		BaseCost:     1000,
		CostGrowth:   1.2,
		MaxLevel:     -1,
		IdleBonus:    1,
		RequiredTier: TierModManager,
	},
	UpgradeVortexIntegration: {
		ID:             UpgradeVortexIntegration,
		Name:           "Vortex Integration",
		Description:    "One-click installs for everyone",
		Category:       CategoryIdle,
		BaseCost:       2500,
		CostGrowth:     1.3,
		MaxLevel:       20,
		IdleMultiplier: 0.05, // +5% per level
		RequiredTier:   TierModManager,
	},
	UpgradeMO2Setup: {
		ID:           UpgradeMO2Setup,
		Name:         "MO2 Setup",
		Description:  "Virtual file system = infinite mods",
		Category:     CategoryIdle,
		BaseCost:     5000,
		CostGrowth:   1.25,
		MaxLevel:     -1,
		IdleBonus:    5,
		RequiredTier: TierModManager,
	},
	UpgradeLOOTAutosort: {
		ID:             UpgradeLOOTAutosort,
		Name:           "LOOT Auto-sort",
		Description:    "Let the algorithm figure it out",
		Category:       CategoryIdle,
		BaseCost:       100000,
		CostGrowth:     1.4,
		MaxLevel:       10,
		IdleMultiplier: 0.1, // +10% per level
		StabilityBonus: 1,
		RequiredTier:   TierAdvancedTools,
	},

	// SKSE upgrades (Tier 3+)
	UpgradeSKSEBasic: {
		ID:              UpgradeSKSEBasic,
		Name:            "SKSE64",
		Description:     "The foundation of all good things",
		Category:        CategorySKSE,
		BaseCost:        1000000,
		CostGrowth:      2.0,
		MaxLevel:        5,
		ClickMultiplier: 0.2,
		IdleMultiplier:  0.2,
		RequiredTier:    TierScriptExtender,
	},
	UpgradeSkyUI: {
		ID:             UpgradeSkyUI,
		Name:           "SkyUI",
		Description:    "Finally a usable inventory",
		Category:       CategorySKSE,
		BaseCost:       2000000,
		CostGrowth:     1.5,
		MaxLevel:       10,
		IdleMultiplier: 0.15,
		RequiredTier:   TierScriptExtender,
	},
	UpgradeMCM: {
		ID:              UpgradeMCM,
		Name:            "Mod Configuration Menu",
		Description:     "Tweak all the settings",
		Category:        CategorySKSE,
		BaseCost:        3000000,
		CostGrowth:      1.6,
		MaxLevel:        5,
		ClickMultiplier: 0.1,
		IdleMultiplier:  0.1,
		RequiredTier:    TierScriptExtender,
	},

	// Graphics upgrades (Tier 4+)
	UpgradeENBSeries: {
		ID:             UpgradeENBSeries,
		Name:           "ENB Series",
		Description:    "Your GPU will thank you (it won't)",
		Category:       CategoryGraphics,
		BaseCost:       10000000,
		CostGrowth:     1.8,
		MaxLevel:       10,
		IdleMultiplier: 0.25,
		RequiredTier:   TierGraphicsENB,
	},
	UpgradeTexture4K: {
		ID:           UpgradeTexture4K,
		Name:         "4K Texture Pack",
		Description:  "Every cheese wheel in stunning detail",
		Category:     CategoryGraphics,
		BaseCost:     15000000,
		CostGrowth:   1.5,
		MaxLevel:     -1,
		IdleBonus:    1000,
		RequiredTier: TierGraphicsENB,
	},
	UpgradeTexture8K: {
		ID:              UpgradeTexture8K,
		Name:            "8K Texture Pack",
		Description:     "Can you even see the difference?",
		Category:        CategoryGraphics,
		BaseCost:        50000000,
		CostGrowth:      2.0,
		MaxLevel:        5,
		IdleMultiplier:  0.5,
		StabilityBonus:  -5, // Negative - reduces stability
		RequiredTier:    TierGraphicsENB,
	},

	// Stability upgrades (available from Tier 2)
	UpgradeCrashFixes: {
		ID:             UpgradeCrashFixes,
		Name:           "Crash Fixes",
		Description:    "Stop CTDs in their tracks",
		Category:       CategoryStability,
		BaseCost:       5000,
		CostGrowth:     1.3,
		MaxLevel:       -1,
		StabilityBonus: 2,
		RequiredTier:   TierModManager,
	},
	UpgradeSSEEngine: {
		ID:             UpgradeSSEEngine,
		Name:           "SSE Engine Fixes",
		Description:    "Bethesda should have done this",
		Category:       CategoryStability,
		BaseCost:       500000,
		CostGrowth:     1.5,
		MaxLevel:       10,
		StabilityBonus: 5,
		RequiredTier:   TierAdvancedTools,
	},
	UpgradeBugFixes: {
		ID:             UpgradeBugFixes,
		Name:           "Unofficial Patch",
		Description:    "The community fixes everything",
		Category:       CategoryStability,
		BaseCost:       50000,
		CostGrowth:     1.4,
		MaxLevel:       20,
		StabilityBonus: 3,
		IdleBonus:      10,
		RequiredTier:   TierAdvancedTools,
	},

	// Prestige upgrades
	UpgradePrestigeClick: {
		ID:              UpgradePrestigeClick,
		Name:            "Enlightened Clicking",
		Description:     "Previous experience guides your hand",
		Category:        CategoryPrestige,
		BaseCost:        1,
		CostGrowth:      2.0,
		MaxLevel:        -1,
		ClickMultiplier: 0.5, // +50% per level
		IsPrestige:      true,
	},
	UpgradePrestigeIdle: {
		ID:             UpgradePrestigeIdle,
		Name:           "Automated Wisdom",
		Description:    "Your mod manager remembers the shortcuts",
		Category:       CategoryPrestige,
		BaseCost:       1,
		CostGrowth:     2.0,
		MaxLevel:       -1,
		IdleMultiplier: 0.5, // +50% per level
		IsPrestige:     true,
	},
	UpgradePrestigeStability: {
		ID:             UpgradePrestigeStability,
		Name:           "Stable Foundation",
		Description:    "Each reinstall makes Skyrim stronger",
		Category:       CategoryPrestige,
		BaseCost:       2,
		CostGrowth:     2.5,
		MaxLevel:       10,
		StabilityBonus: 10,
		IsPrestige:     true,
	},
}

// GetUpgrade returns an upgrade by ID
func GetUpgrade(id UpgradeID) (Upgrade, bool) {
	u, ok := AllUpgrades[id]
	return u, ok
}

// GetUpgradesByCategory returns all upgrades in a category
func GetUpgradesByCategory(cat UpgradeCategory) []Upgrade {
	var result []Upgrade
	for _, u := range AllUpgrades {
		if u.Category == cat {
			result = append(result, u)
		}
	}
	return result
}

// GetUpgradesByTier returns all upgrades available at a given tier
func GetUpgradesByTier(tier ProgressionTier) []Upgrade {
	var result []Upgrade
	for _, u := range AllUpgrades {
		if u.RequiredTier <= tier && !u.IsPrestige {
			result = append(result, u)
		}
	}
	return result
}

// GetPrestigeUpgrades returns all prestige upgrades
func GetPrestigeUpgrades() []Upgrade {
	var result []Upgrade
	for _, u := range AllUpgrades {
		if u.IsPrestige {
			result = append(result, u)
		}
	}
	return result
}
