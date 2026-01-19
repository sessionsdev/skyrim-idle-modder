package events

import (
	"skyrim-idle-modder/internal/core"
)

// Achievement represents an unlockable achievement
type Achievement struct {
	ID          core.AchievementID
	Name        string
	Description string
	Category    string
	Hidden      bool   // Hidden achievements don't show until unlocked
}

// AllAchievements contains all achievement definitions
var AllAchievements = map[core.AchievementID]Achievement{
	// Click achievements
	"first_click": {
		ID:          "first_click",
		Name:        "Baby's First Mod",
		Description: "Click the install button for the first time",
		Category:    "Clicking",
	},
	"click_100": {
		ID:          "click_100",
		Name:        "Carpal Tunnel Incoming",
		Description: "Click 100 times",
		Category:    "Clicking",
	},
	"click_1000": {
		ID:          "click_1000",
		Name:        "Professional Clicker",
		Description: "Click 1,000 times",
		Category:    "Clicking",
	},
	"click_10000": {
		ID:          "click_10000",
		Name:        "Human Macro",
		Description: "Click 10,000 times",
		Category:    "Clicking",
	},
	"click_100000": {
		ID:          "click_100000",
		Name:        "The Machine",
		Description: "Click 100,000 times",
		Category:    "Clicking",
	},

	// Mod achievements
	"mods_10": {
		ID:          "mods_10",
		Name:        "Getting Started",
		Description: "Install 10 mods",
		Category:    "Mods",
	},
	"mods_100": {
		ID:          "mods_100",
		Name:        "Respectable Collection",
		Description: "Install 100 mods",
		Category:    "Mods",
	},
	"mods_500": {
		ID:          "mods_500",
		Name:        "This Is Fine",
		Description: "Install 500 mods",
		Category:    "Mods",
	},
	"mods_1000": {
		ID:          "mods_1000",
		Name:        "Load Order Manager",
		Description: "Install 1,000 mods",
		Category:    "Mods",
	},
	"mods_5000": {
		ID:          "mods_5000",
		Name:        "Mod Hoarder",
		Description: "Install 5,000 mods",
		Category:    "Mods",
		Hidden:      true,
	},

	// Currency achievements
	"mp_1000": {
		ID:          "mp_1000",
		Name:        "First Thousand",
		Description: "Earn 1,000 lifetime mod points",
		Category:    "Currency",
	},
	"mp_1000000": {
		ID:          "mp_1000000",
		Name:        "Millionaire Modder",
		Description: "Earn 1,000,000 lifetime mod points",
		Category:    "Currency",
	},
	"mp_1000000000": {
		ID:          "mp_1000000000",
		Name:        "Mod Billionaire",
		Description: "Earn 1,000,000,000 lifetime mod points",
		Category:    "Currency",
	},

	// Tier achievements
	"tier_1": {
		ID:          "tier_1",
		Name:        "Organized Chaos",
		Description: "Unlock Mod Manager tier",
		Category:    "Progression",
	},
	"tier_2": {
		ID:          "tier_2",
		Name:        "Power User",
		Description: "Unlock Advanced Tools tier",
		Category:    "Progression",
	},
	"tier_3": {
		ID:          "tier_3",
		Name:        "Script Kiddie",
		Description: "Unlock Script Extender tier",
		Category:    "Progression",
	},
	"tier_4": {
		ID:          "tier_4",
		Name:        "Graphics Guru",
		Description: "Unlock Graphics & ENB tier",
		Category:    "Progression",
	},
	"tier_5": {
		ID:          "tier_5",
		Name:        "The Perfect Setup",
		Description: "Achieve Perfect Load Order",
		Category:    "Progression",
	},

	// Prestige achievements
	"prestige_1": {
		ID:          "prestige_1",
		Name:        "Fresh Start",
		Description: "Prestige for the first time",
		Category:    "Prestige",
	},
	"prestige_5": {
		ID:          "prestige_5",
		Name:        "Eternal Return",
		Description: "Prestige 5 times",
		Category:    "Prestige",
	},
	"prestige_10": {
		ID:          "prestige_10",
		Name:        "Groundhog Modder",
		Description: "Prestige 10 times",
		Category:    "Prestige",
	},

	// CTD achievements
	"ctd_1": {
		ID:          "ctd_1",
		Name:        "First Crash",
		Description: "Experience your first CTD",
		Category:    "Crashes",
	},
	"ctd_10": {
		ID:          "ctd_10",
		Name:        "Crash Test Dummy",
		Description: "Experience 10 CTDs",
		Category:    "Crashes",
	},
	"ctd_100": {
		ID:          "ctd_100",
		Name:        "Crash Expert",
		Description: "Experience 100 CTDs",
		Category:    "Crashes",
	},
	"ctd_1000": {
		ID:          "ctd_1000",
		Name:        "CTD Whisperer",
		Description: "Experience 1,000 CTDs",
		Category:    "Crashes",
		Hidden:      true,
	},

	// Special/funny achievements
	"stability_0": {
		ID:          "stability_0",
		Name:        "Living Dangerously",
		Description: "Reach 0% stability",
		Category:    "Special",
		Hidden:      true,
	},
	"time_24": {
		ID:          "time_24",
		Name:        "No Sleep Till Modded",
		Description: "Spend 24 hours modding",
		Category:    "Time",
	},
	"time_100": {
		ID:          "time_100",
		Name:        "Dedicated Modder",
		Description: "Spend 100 hours modding",
		Category:    "Time",
	},
	"time_1000": {
		ID:          "time_1000",
		Name:        "Professional Modder",
		Description: "Spend 1,000 hours modding",
		Category:    "Time",
	},
	"playing_0": {
		ID:          "playing_0",
		Name:        "The True Skyrim Experience",
		Description: "Spend 100+ hours modding with 0 hours playing",
		Category:    "Special",
		Hidden:      true,
	},

	// Upgrade achievements
	"upgrades_10": {
		ID:          "upgrades_10",
		Name:        "Upgrader",
		Description: "Purchase 10 total upgrade levels",
		Category:    "Upgrades",
	},
	"upgrades_50": {
		ID:          "upgrades_50",
		Name:        "Optimizer",
		Description: "Purchase 50 total upgrade levels",
		Category:    "Upgrades",
	},
	"upgrades_100": {
		ID:          "upgrades_100",
		Name:        "Maximizer",
		Description: "Purchase 100 total upgrade levels",
		Category:    "Upgrades",
	},
}

// AchievementChecker checks for newly unlocked achievements
type AchievementChecker struct {
	dispatcher *Dispatcher
}

// NewAchievementChecker creates a new achievement checker
func NewAchievementChecker(dispatcher *Dispatcher) *AchievementChecker {
	return &AchievementChecker{
		dispatcher: dispatcher,
	}
}

// CheckAchievements checks all achievements and unlocks any newly earned ones
func (c *AchievementChecker) CheckAchievements(player *core.PlayerState) []core.AchievementID {
	var newAchievements []core.AchievementID

	// Click achievements
	clickAchievements := map[uint64]core.AchievementID{
		1:      "first_click",
		100:    "click_100",
		1000:   "click_1000",
		10000:  "click_10000",
		100000: "click_100000",
	}
	for threshold, id := range clickAchievements {
		if player.TotalClicks >= threshold {
			if player.AddAchievement(id) {
				newAchievements = append(newAchievements, id)
			}
		}
	}

	// Mod achievements
	modAchievements := map[uint64]core.AchievementID{
		10:   "mods_10",
		100:  "mods_100",
		500:  "mods_500",
		1000: "mods_1000",
		5000: "mods_5000",
	}
	for threshold, id := range modAchievements {
		if player.ModsInstalled >= threshold {
			if player.AddAchievement(id) {
				newAchievements = append(newAchievements, id)
			}
		}
	}

	// Currency achievements
	mpAchievements := map[float64]core.AchievementID{
		1000:       "mp_1000",
		1000000:    "mp_1000000",
		1000000000: "mp_1000000000",
	}
	for threshold, id := range mpAchievements {
		if player.TotalModPoints >= threshold {
			if player.AddAchievement(id) {
				newAchievements = append(newAchievements, id)
			}
		}
	}

	// Tier achievements
	tierAchievements := map[core.ProgressionTier]core.AchievementID{
		core.TierModManager:       "tier_1",
		core.TierAdvancedTools:    "tier_2",
		core.TierScriptExtender:   "tier_3",
		core.TierGraphicsENB:      "tier_4",
		core.TierPerfectLoadOrder: "tier_5",
	}
	for tier, id := range tierAchievements {
		if player.CurrentTier >= tier {
			if player.AddAchievement(id) {
				newAchievements = append(newAchievements, id)
			}
		}
	}

	// Prestige achievements
	prestigeAchievements := map[int]core.AchievementID{
		1:  "prestige_1",
		5:  "prestige_5",
		10: "prestige_10",
	}
	for threshold, id := range prestigeAchievements {
		if player.PrestigeCount >= threshold {
			if player.AddAchievement(id) {
				newAchievements = append(newAchievements, id)
			}
		}
	}

	// CTD achievements
	ctdAchievements := map[uint64]core.AchievementID{
		1:    "ctd_1",
		10:   "ctd_10",
		100:  "ctd_100",
		1000: "ctd_1000",
	}
	for threshold, id := range ctdAchievements {
		if player.CTDCount >= threshold {
			if player.AddAchievement(id) {
				newAchievements = append(newAchievements, id)
			}
		}
	}

	// Time achievements
	timeAchievements := map[float64]core.AchievementID{
		24:   "time_24",
		100:  "time_100",
		1000: "time_1000",
	}
	for threshold, id := range timeAchievements {
		if player.HoursModding >= threshold {
			if player.AddAchievement(id) {
				newAchievements = append(newAchievements, id)
			}
		}
	}

	// Upgrade achievements
	totalUpgrades := player.GetTotalUpgradeLevels()
	upgradeAchievements := map[int]core.AchievementID{
		10:  "upgrades_10",
		50:  "upgrades_50",
		100: "upgrades_100",
	}
	for threshold, id := range upgradeAchievements {
		if totalUpgrades >= threshold {
			if player.AddAchievement(id) {
				newAchievements = append(newAchievements, id)
			}
		}
	}

	// Special achievements
	if player.Stability <= 0 {
		if player.AddAchievement("stability_0") {
			newAchievements = append(newAchievements, "stability_0")
		}
	}

	if player.HoursModding >= 100 && player.HoursPlaying == 0 {
		if player.AddAchievement("playing_0") {
			newAchievements = append(newAchievements, "playing_0")
		}
	}

	// Dispatch events for new achievements
	for _, id := range newAchievements {
		if c.dispatcher != nil {
			achievement := AllAchievements[id]
			c.dispatcher.Emit(EventAchievementUnlocked, achievement)
		}
	}

	return newAchievements
}

// GetAchievement returns an achievement by ID
func GetAchievement(id core.AchievementID) (Achievement, bool) {
	a, ok := AllAchievements[id]
	return a, ok
}

// GetAllAchievements returns all achievements
func GetAllAchievements() []Achievement {
	result := make([]Achievement, 0, len(AllAchievements))
	for _, a := range AllAchievements {
		result = append(result, a)
	}
	return result
}

// GetAchievementsByCategory returns achievements in a category
func GetAchievementsByCategory(category string) []Achievement {
	var result []Achievement
	for _, a := range AllAchievements {
		if a.Category == category {
			result = append(result, a)
		}
	}
	return result
}
