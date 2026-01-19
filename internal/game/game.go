package game

import (
	"math/rand"
	"skyrim-idle-modder/internal/core"
	"skyrim-idle-modder/internal/economy"
	"skyrim-idle-modder/internal/events"
	"skyrim-idle-modder/internal/save"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	ScreenWidth  = 1280
	ScreenHeight = 720
)

// Game implements ebiten.Game interface
type Game struct {
	state       *State
	player      *core.PlayerState
	calculator  *economy.Calculator
	ticker      *Ticker
	saveManager *save.Manager
	dispatcher  *events.Dispatcher

	// UI callback handlers (set by UI)
	onClickInstall func()
	onBuyUpgrade   func(core.UpgradeID)
	onPrestige     func()

	// Offline progress result
	offlineResult *economy.OfflineResult

	// Last mod installed (for UI display)
	lastModName    string
	lastModConflict bool
}

// NewGame creates a new game instance
func NewGame() (*Game, error) {
	// Seed random
	rand.Seed(time.Now().UnixNano())

	// Create save manager
	saveManager, err := save.NewManager()
	if err != nil {
		return nil, err
	}

	// Create or load player
	var player *core.PlayerState
	if saveManager.Exists() {
		player, err = saveManager.Load()
		if err != nil {
			// Failed to load, start fresh
			player = core.NewPlayerState()
		}
	} else {
		player = core.NewPlayerState()
	}

	// Create components
	dispatcher := events.NewDispatcher()
	calculator := economy.NewCalculator()
	ticker := NewTicker(calculator, dispatcher)
	state := NewState()

	g := &Game{
		state:       state,
		player:      player,
		calculator:  calculator,
		ticker:      ticker,
		saveManager: saveManager,
		dispatcher:  dispatcher,
	}

	// Calculate offline progress if applicable
	if saveManager.Exists() {
		offlineResult := economy.CalculateOfflineProgress(player)
		if offlineResult.ModPointsEarned > 0 {
			g.offlineResult = &offlineResult
			economy.ApplyOfflineProgress(player, offlineResult)
		}
	}

	// Set up event handlers
	g.setupEventHandlers()

	// Mark as playing
	state.SetPhase(PhasePlaying)

	return g, nil
}

func (g *Game) setupEventHandlers() {
	// Log achievements when unlocked
	g.dispatcher.Subscribe(events.EventAchievementUnlocked, func(e events.Event) {
		// Could show UI notification here
	})

	// Handle random events
	g.dispatcher.Subscribe(events.EventRandomEvent, func(e events.Event) {
		// Could show UI notification here
	})

	// Handle CTDs
	g.dispatcher.Subscribe(events.EventCTD, func(e events.Event) {
		// Could show UI notification here
	})
}

// Update is called every tick (1/60 second by default)
func (g *Game) Update() error {
	if !g.state.IsPlaying() {
		return nil
	}

	// Process game tick
	g.ticker.Tick(g.player)

	// Auto-save
	if g.saveManager.ShouldAutoSave() {
		g.player.LastPlayTime = time.Now()
		_ = g.saveManager.Save(g.player)
	}

	return nil
}

// Draw is called every frame
func (g *Game) Draw(screen *ebiten.Image) {
	// UI draws itself - this is a placeholder
	// The actual UI is managed externally
}

// Layout returns the game's screen dimensions
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// HandleClick processes a click on the install button
func (g *Game) HandleClick() {
	earned := g.calculator.ProcessClick(g.player)

	// Generate random mod name
	modName := core.GetRandomModName()
	isConflict := rand.Float32() < 0.1 // 10% chance of conflict

	g.player.AddMod(modName, isConflict)
	g.lastModName = modName
	g.lastModConflict = isConflict

	// Emit event
	g.dispatcher.Emit(events.EventModInstalled, events.ModInstalledEventData{
		ModName:         modName,
		ModPointsEarned: earned,
		IsConflict:      isConflict,
	})

	if isConflict {
		g.dispatcher.Emit(events.EventConflict, events.ConflictEventData{
			ModA:        modName,
			ModB:        "Another Mod",
			Description: core.GetRandomConflict(),
		})
	}
}

// BuyUpgrade attempts to purchase an upgrade
func (g *Game) BuyUpgrade(upgradeID core.UpgradeID) bool {
	if g.calculator.BuyUpgrade(g.player, upgradeID) {
		upgrade, _ := core.GetUpgrade(upgradeID)
		level := g.player.GetUpgradeLevel(upgradeID)
		cost := economy.CalculateUpgradeCost(upgrade, level-1)

		g.dispatcher.Emit(events.EventUpgradePurchased, events.UpgradePurchasedEventData{
			UpgradeID:   string(upgradeID),
			UpgradeName: upgrade.Name,
			NewLevel:    level,
			Cost:        cost,
		})

		return true
	}
	return false
}

// BuyMaxUpgrade buys maximum levels of an upgrade
func (g *Game) BuyMaxUpgrade(upgradeID core.UpgradeID) int {
	return g.calculator.BuyMaxUpgrade(g.player, upgradeID)
}

// Prestige performs a prestige reset
func (g *Game) Prestige() bool {
	if !g.calculator.CanPrestige(g.player) {
		return false
	}

	reward := g.calculator.Prestige(g.player)

	g.dispatcher.Emit(events.EventPrestige, events.PrestigeEventData{
		PrestigeCount: g.player.PrestigeCount,
		PointsEarned:  reward.PrestigePointsEarned,
		TotalPoints:   g.player.PrestigePoints,
	})

	return true
}

// GetPlayer returns the player state
func (g *Game) GetPlayer() *core.PlayerState {
	return g.player
}

// GetCalculator returns the economy calculator
func (g *Game) GetCalculator() *economy.Calculator {
	return g.calculator
}

// GetState returns the game state
func (g *Game) GetState() *State {
	return g.state
}

// GetDispatcher returns the event dispatcher
func (g *Game) GetDispatcher() *events.Dispatcher {
	return g.dispatcher
}

// GetTicker returns the game ticker
func (g *Game) GetTicker() *Ticker {
	return g.ticker
}

// GetOfflineResult returns the offline progress result (if any)
func (g *Game) GetOfflineResult() *economy.OfflineResult {
	return g.offlineResult
}

// ClearOfflineResult clears the offline result after displaying
func (g *Game) ClearOfflineResult() {
	g.offlineResult = nil
}

// GetLastMod returns the last installed mod info
func (g *Game) GetLastMod() (string, bool) {
	return g.lastModName, g.lastModConflict
}

// Save saves the game
func (g *Game) Save() error {
	g.player.LastPlayTime = time.Now()
	return g.saveManager.Save(g.player)
}

// CanPrestige returns whether prestige is available
func (g *Game) CanPrestige() bool {
	return g.calculator.CanPrestige(g.player)
}

// GetPrestigeReward returns the potential prestige reward
func (g *Game) GetPrestigeReward() core.PrestigeReward {
	return core.CalculatePrestigeReward(g.player)
}

// GetActiveEvent returns the currently active random event
func (g *Game) GetActiveEvent() *events.RandomEventDefinition {
	return g.ticker.GetActiveEvent()
}
