package game

import (
	"skyrim-idle-modder/internal/core"
	"skyrim-idle-modder/internal/economy"
	"skyrim-idle-modder/internal/events"
	"time"
)

// Ticker handles game tick updates
type Ticker struct {
	calculator      *economy.Calculator
	eventGen        *events.RandomEventGenerator
	achievementCheck *events.AchievementChecker
	dispatcher      *events.Dispatcher

	lastTick        time.Time
	lastAchievementCheck time.Time
	lastCTDCheck    time.Time
}

// NewTicker creates a new game ticker
func NewTicker(calc *economy.Calculator, dispatcher *events.Dispatcher) *Ticker {
	return &Ticker{
		calculator:           calc,
		eventGen:             events.NewRandomEventGenerator(),
		achievementCheck:     events.NewAchievementChecker(dispatcher),
		dispatcher:           dispatcher,
		lastTick:             time.Now(),
		lastAchievementCheck: time.Now(),
		lastCTDCheck:         time.Now(),
	}
}

// TickResult contains the results of a game tick
type TickResult struct {
	DeltaTime       float64
	IdleEarned      float64
	RandomEvent     *events.RandomEventDefinition
	NewAchievements []core.AchievementID
	CTDOccurred     bool
	CTDReason       string
}

// Tick processes a game tick and returns results
func (t *Ticker) Tick(player *core.PlayerState) TickResult {
	now := time.Now()
	delta := now.Sub(t.lastTick).Seconds()
	t.lastTick = now

	result := TickResult{
		DeltaTime: delta,
	}

	// Apply event multiplier to idle rate
	eventMultiplier := t.eventGen.GetCurrentMultiplier()

	// Process idle income
	baseEarned := t.calculator.ProcessTick(player, delta)
	result.IdleEarned = baseEarned * eventMultiplier

	// Apply the multiplier bonus (already added base to player, add extra)
	if eventMultiplier != 1.0 {
		extra := baseEarned * (eventMultiplier - 1.0)
		player.Earn(extra)
	}

	// Check for random events
	if event := t.eventGen.Check(); event != nil {
		result.RandomEvent = event
		if t.dispatcher != nil {
			t.dispatcher.Emit(events.EventRandomEvent, events.RandomEventData{
				EventName:   event.Name,
				Description: event.Description,
				Duration:    event.Duration,
				Multiplier:  event.Multiplier,
				IsBuff:      event.IsBuff,
			})
		}
	}

	// Check for CTD (every 10 seconds)
	if now.Sub(t.lastCTDCheck) >= 10*time.Second {
		t.lastCTDCheck = now
		if events.CheckForCTD(player.Stability) {
			result.CTDOccurred = true
			result.CTDReason = events.GetRandomCTDReason()
			player.CTDCount++
			// Reduce stability on CTD
			player.Stability -= 5
			if player.Stability < 0 {
				player.Stability = 0
			}
			if t.dispatcher != nil {
				t.dispatcher.Emit(events.EventCTD, events.CTDEventData{
					Reason:       result.CTDReason,
					StabilityLost: 5,
					CTDCount:     player.CTDCount,
				})
			}
		}
	}

	// Check achievements (every 5 seconds)
	if now.Sub(t.lastAchievementCheck) >= 5*time.Second {
		t.lastAchievementCheck = now
		result.NewAchievements = t.achievementCheck.CheckAchievements(player)
	}

	// Auto-unlock tiers
	t.checkTierUnlock(player)

	// Update last play time
	player.LastPlayTime = now

	return result
}

// checkTierUnlock checks and unlocks the next tier if affordable
func (t *Ticker) checkTierUnlock(player *core.PlayerState) {
	for t.calculator.CanUnlockNextTier(player) {
		oldTier := player.CurrentTier
		if t.calculator.UnlockNextTier(player) {
			newTierInfo := core.GetTierInfo(player.CurrentTier)
			if t.dispatcher != nil {
				t.dispatcher.Emit(events.EventTierUnlocked, events.TierUnlockedEventData{
					TierName:   newTierInfo.Name,
					TierNumber: int(player.CurrentTier),
					Unlocks:    newTierInfo.Unlocks,
				})
			}
		}
		// Prevent infinite loop
		if player.CurrentTier == oldTier {
			break
		}
	}
}

// GetActiveEvent returns the current active random event
func (t *Ticker) GetActiveEvent() *events.RandomEventDefinition {
	return t.eventGen.GetActiveEvent()
}

// GetEventRemainingTime returns remaining time on active event
func (t *Ticker) GetEventRemainingTime() time.Duration {
	return t.eventGen.GetRemainingTime()
}

// GetEventMultiplier returns the current event multiplier
func (t *Ticker) GetEventMultiplier() float64 {
	return t.eventGen.GetCurrentMultiplier()
}
