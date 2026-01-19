package core

import (
	"time"
)

// PlayerState represents the complete player save data
type PlayerState struct {
	// Resources
	ModPoints      float64 // Current mod points
	TotalModPoints float64 // Lifetime mod points earned
	Stability      float64 // Current stability percentage (0-100)

	// Statistics
	TotalClicks   uint64  // Total clicks made
	HoursModding  float64 // Time spent in game
	HoursPlaying  float64 // Time actually playing Skyrim (always 0, the joke)
	CTDCount      uint64  // Number of CTDs experienced
	ModsInstalled uint64  // Total mods "installed"

	// Progression
	CurrentTier ProgressionTier       // Current progression tier
	Upgrades    map[UpgradeID]int     // Upgrade levels owned

	// Prestige
	PrestigeCount   int                   // Number of prestiges
	PrestigePoints  float64               // Current prestige points
	PrestigeUpgrades map[UpgradeID]int    // Prestige upgrade levels

	// Achievements
	Achievements []AchievementID

	// Installed mods list (for display)
	InstalledMods []InstalledMod

	// Timing
	LastSaveTime time.Time // When the game was last saved
	LastPlayTime time.Time // When the game was last played (for offline progress)
	GameStartTime time.Time // When this save was first created

	// Version for migration
	SaveVersion int
}

// InstalledMod represents a mod in the player's mod list
type InstalledMod struct {
	Name        string
	InstallTime time.Time
	IsConflict  bool
}

// AchievementID uniquely identifies an achievement
type AchievementID string

// NewPlayerState creates a new player state with default values
func NewPlayerState() *PlayerState {
	now := time.Now()
	return &PlayerState{
		ModPoints:        0,
		TotalModPoints:   0,
		Stability:        100,
		TotalClicks:      0,
		HoursModding:     0,
		HoursPlaying:     0, // Always 0
		CTDCount:         0,
		ModsInstalled:    0,
		CurrentTier:      TierManualInstallation,
		Upgrades:         make(map[UpgradeID]int),
		PrestigeCount:    0,
		PrestigePoints:   0,
		PrestigeUpgrades: make(map[UpgradeID]int),
		Achievements:     []AchievementID{},
		InstalledMods:    []InstalledMod{},
		LastSaveTime:     now,
		LastPlayTime:     now,
		GameStartTime:    now,
		SaveVersion:      1,
	}
}

// GetUpgradeLevel returns the current level of an upgrade
func (p *PlayerState) GetUpgradeLevel(id UpgradeID) int {
	return p.Upgrades[id]
}

// GetPrestigeUpgradeLevel returns the current level of a prestige upgrade
func (p *PlayerState) GetPrestigeUpgradeLevel(id UpgradeID) int {
	return p.PrestigeUpgrades[id]
}

// HasAchievement checks if the player has a specific achievement
func (p *PlayerState) HasAchievement(id AchievementID) bool {
	for _, a := range p.Achievements {
		if a == id {
			return true
		}
	}
	return false
}

// AddAchievement adds an achievement if not already owned
func (p *PlayerState) AddAchievement(id AchievementID) bool {
	if p.HasAchievement(id) {
		return false
	}
	p.Achievements = append(p.Achievements, id)
	return true
}

// AddMod adds a mod to the installed list
func (p *PlayerState) AddMod(name string, isConflict bool) {
	mod := InstalledMod{
		Name:        name,
		InstallTime: time.Now(),
		IsConflict:  isConflict,
	}
	// Keep only last 50 mods for display
	if len(p.InstalledMods) >= 50 {
		p.InstalledMods = p.InstalledMods[1:]
	}
	p.InstalledMods = append(p.InstalledMods, mod)
	p.ModsInstalled++
}

// CanAfford checks if the player can afford a cost
func (p *PlayerState) CanAfford(cost float64) bool {
	return p.ModPoints >= cost
}

// CanAffordPrestige checks if the player can afford a prestige cost
func (p *PlayerState) CanAffordPrestige(cost float64) bool {
	return p.PrestigePoints >= cost
}

// Spend deducts mod points if affordable
func (p *PlayerState) Spend(amount float64) bool {
	if !p.CanAfford(amount) {
		return false
	}
	p.ModPoints -= amount
	return true
}

// SpendPrestige deducts prestige points if affordable
func (p *PlayerState) SpendPrestige(amount float64) bool {
	if !p.CanAffordPrestige(amount) {
		return false
	}
	p.PrestigePoints -= amount
	return true
}

// Earn adds mod points
func (p *PlayerState) Earn(amount float64) {
	p.ModPoints += amount
	p.TotalModPoints += amount
}

// ResetForPrestige resets appropriate values for a prestige
func (p *PlayerState) ResetForPrestige(prestigePointsEarned float64) {
	p.ModPoints = 0
	p.Stability = 100
	p.CurrentTier = TierManualInstallation
	p.Upgrades = make(map[UpgradeID]int)
	p.InstalledMods = []InstalledMod{}

	p.PrestigeCount++
	p.PrestigePoints += prestigePointsEarned
}

// GetTotalUpgradeLevels returns the sum of all upgrade levels
func (p *PlayerState) GetTotalUpgradeLevels() int {
	total := 0
	for _, level := range p.Upgrades {
		total += level
	}
	return total
}
