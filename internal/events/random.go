package events

import (
	"math/rand"
	"time"
)

// RandomEventChance is the probability of a random event per check (10%)
const RandomEventChance = 0.10

// RandomEventCheckInterval is how often to check for random events
const RandomEventCheckInterval = 30 * time.Second

// RandomEventDefinition defines a random event
type RandomEventDefinition struct {
	Name        string
	Description string
	Duration    time.Duration
	Multiplier  float64  // Income multiplier (1.5 = +50%, 0.5 = -50%)
	IsBuff      bool
	Weight      int      // Relative weight for selection
}

// AllRandomEvents contains all possible random events
var AllRandomEvents = []RandomEventDefinition{
	// Positive events (buffs)
	{
		Name:        "Nexus Premium Sale!",
		Description: "50% off premium membership - downloads are BLAZING!",
		Duration:    60 * time.Second,
		Multiplier:  1.5,
		IsBuff:      true,
		Weight:      20,
	},
	{
		Name:        "Mod Author Streak!",
		Description: "Your favorite mod author just released 5 updates!",
		Duration:    45 * time.Second,
		Multiplier:  1.3,
		IsBuff:      true,
		Weight:      25,
	},
	{
		Name:        "Legendary Mod Found!",
		Description: "You discovered an amazing mod with 0 endorsements!",
		Duration:    30 * time.Second,
		Multiplier:  2.0,
		IsBuff:      true,
		Weight:      5,
	},
	{
		Name:        "Weekend Modding Session",
		Description: "No work tomorrow - time to mod all night!",
		Duration:    90 * time.Second,
		Multiplier:  1.25,
		IsBuff:      true,
		Weight:      15,
	},
	{
		Name:        "Fresh Coffee",
		Description: "Caffeine-powered modding efficiency!",
		Duration:    30 * time.Second,
		Multiplier:  1.4,
		IsBuff:      true,
		Weight:      20,
	},
	{
		Name:        "LOOT Just Works",
		Description: "For once, auto-sort got everything right!",
		Duration:    60 * time.Second,
		Multiplier:  1.35,
		IsBuff:      true,
		Weight:      10,
	},
	{
		Name:        "Endorsed!",
		Description: "Someone endorsed your mod - wait, you have a mod?",
		Duration:    20 * time.Second,
		Multiplier:  1.75,
		IsBuff:      true,
		Weight:      8,
	},

	// Negative events (debuffs)
	{
		Name:        "Bethesda Released an Update",
		Description: "SKSE is broken. Again.",
		Duration:    60 * time.Second,
		Multiplier:  0.5,
		IsBuff:      false,
		Weight:      10,
	},
	{
		Name:        "Nexus is Down",
		Description: "503 Service Unavailable. Please wait...",
		Duration:    45 * time.Second,
		Multiplier:  0.3,
		IsBuff:      false,
		Weight:      15,
	},
	{
		Name:        "Mod Hidden by Author",
		Description: "That essential mod you needed? Gone. Reduced to atoms.",
		Duration:    30 * time.Second,
		Multiplier:  0.7,
		IsBuff:      false,
		Weight:      12,
	},
	{
		Name:        "Update Broke Save",
		Description: "Your 200-hour save is now corrupted. Classic.",
		Duration:    40 * time.Second,
		Multiplier:  0.6,
		IsBuff:      false,
		Weight:      8,
	},
	{
		Name:        "Antivirus False Positive",
		Description: "Windows Defender quarantined SKSE again...",
		Duration:    30 * time.Second,
		Multiplier:  0.75,
		IsBuff:      false,
		Weight:      10,
	},
	{
		Name:        "Russian Mod Drama",
		Description: "Half the nexus is fighting about translation credits",
		Duration:    45 * time.Second,
		Multiplier:  0.8,
		IsBuff:      false,
		Weight:      7,
	},
	{
		Name:        "Cat Walked on Keyboard",
		Description: "Load order completely randomized",
		Duration:    20 * time.Second,
		Multiplier:  0.5,
		IsBuff:      false,
		Weight:      10,
	},

	// Neutral/special events
	{
		Name:        "Mod Drama Spectator",
		Description: "Watching comments section battle - very distracting",
		Duration:    30 * time.Second,
		Multiplier:  1.0,
		IsBuff:      true,
		Weight:      5,
	},
}

// RandomEventGenerator generates random events
type RandomEventGenerator struct {
	lastCheck     time.Time
	activeEvent   *RandomEventDefinition
	eventEndTime  time.Time
}

// NewRandomEventGenerator creates a new random event generator
func NewRandomEventGenerator() *RandomEventGenerator {
	return &RandomEventGenerator{
		lastCheck: time.Now(),
	}
}

// Check checks if a random event should occur and returns it
func (g *RandomEventGenerator) Check() *RandomEventDefinition {
	now := time.Now()

	// Don't check if not enough time has passed
	if now.Sub(g.lastCheck) < RandomEventCheckInterval {
		return nil
	}
	g.lastCheck = now

	// Don't start new event if one is active
	if g.IsEventActive() {
		return nil
	}

	// Roll for random event
	if rand.Float64() > RandomEventChance {
		return nil
	}

	// Select a random event based on weights
	event := g.selectRandomEvent()
	g.activeEvent = &event
	g.eventEndTime = now.Add(event.Duration)

	return &event
}

// selectRandomEvent selects an event based on weights
func (g *RandomEventGenerator) selectRandomEvent() RandomEventDefinition {
	totalWeight := 0
	for _, e := range AllRandomEvents {
		totalWeight += e.Weight
	}

	roll := rand.Intn(totalWeight)
	cumulative := 0

	for _, e := range AllRandomEvents {
		cumulative += e.Weight
		if roll < cumulative {
			return e
		}
	}

	return AllRandomEvents[0]
}

// IsEventActive returns whether a random event is currently active
func (g *RandomEventGenerator) IsEventActive() bool {
	if g.activeEvent == nil {
		return false
	}
	return time.Now().Before(g.eventEndTime)
}

// GetActiveEvent returns the currently active event, if any
func (g *RandomEventGenerator) GetActiveEvent() *RandomEventDefinition {
	if !g.IsEventActive() {
		g.activeEvent = nil
		return nil
	}
	return g.activeEvent
}

// GetRemainingTime returns the remaining duration of the active event
func (g *RandomEventGenerator) GetRemainingTime() time.Duration {
	if !g.IsEventActive() {
		return 0
	}
	return time.Until(g.eventEndTime)
}

// GetCurrentMultiplier returns the current income multiplier from events
func (g *RandomEventGenerator) GetCurrentMultiplier() float64 {
	event := g.GetActiveEvent()
	if event == nil {
		return 1.0
	}
	return event.Multiplier
}

// CTDChance calculates the chance of a CTD based on stability
func CTDChance(stability float64) float64 {
	if stability >= 100 {
		return 0
	}
	// Lower stability = higher CTD chance
	// At 50% stability, ~2% chance per check
	// At 0% stability, ~10% chance per check
	return (100 - stability) / 1000
}

// CheckForCTD rolls for a CTD based on stability
func CheckForCTD(stability float64) bool {
	return rand.Float64() < CTDChance(stability)
}

// CTDReasons contains funny CTD reasons
var CTDReasons = []string{
	"Papyrus stack dump detected",
	"Memory allocation failed (you have 32GB RAM)",
	"Dragon spawned inside mammoth",
	"NPC tried to sit in occupied chair",
	"Follower clipped through floor",
	"ENB ran out of VRAM (again)",
	"Script lag exceeded 10 seconds",
	"Belethor's shop imploded",
	"Too many cheese wheels in one cell",
	"Guard tried to give speech underwater",
	"Horse physics achieved orbit",
	"Mod Organizer 2 had an existential crisis",
	"SKSE forgot how to SKSE",
	"Nazeem ascended to the Cloud District (literally)",
	"Your character looked at the sun through ENB",
}

// GetRandomCTDReason returns a random funny CTD reason
func GetRandomCTDReason() string {
	return CTDReasons[rand.Intn(len(CTDReasons))]
}
