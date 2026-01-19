package events

import "time"

// EventType represents the type of game event
type EventType int

const (
	EventNone EventType = iota
	EventClick
	EventModInstalled
	EventUpgradePurchased
	EventTierUnlocked
	EventPrestige
	EventAchievementUnlocked
	EventRandomEvent
	EventCTD
	EventConflict
)

// Event represents a game event
type Event struct {
	Type      EventType
	Data      interface{}
	Timestamp time.Time
}

// ClickEventData contains data for click events
type ClickEventData struct {
	ModPointsEarned float64
	TotalClicks     uint64
}

// ModInstalledEventData contains data for mod installation events
type ModInstalledEventData struct {
	ModName         string
	ModPointsEarned float64
	IsConflict      bool
}

// UpgradePurchasedEventData contains data for upgrade purchase events
type UpgradePurchasedEventData struct {
	UpgradeID   string
	UpgradeName string
	NewLevel    int
	Cost        float64
}

// TierUnlockedEventData contains data for tier unlock events
type TierUnlockedEventData struct {
	TierName    string
	TierNumber  int
	Unlocks     []string
}

// PrestigeEventData contains data for prestige events
type PrestigeEventData struct {
	PrestigeCount  int
	PointsEarned   float64
	TotalPoints    float64
}

// RandomEventData contains data for random events
type RandomEventData struct {
	EventName   string
	Description string
	Duration    time.Duration
	Multiplier  float64
	IsBuff      bool
}

// CTDEventData contains data for CTD (crash) events
type CTDEventData struct {
	Reason       string
	StabilityLost float64
	CTDCount     uint64
}

// ConflictEventData contains data for mod conflict events
type ConflictEventData struct {
	ModA        string
	ModB        string
	Description string
}

// NewEvent creates a new event
func NewEvent(eventType EventType, data interface{}) Event {
	return Event{
		Type:      eventType,
		Data:      data,
		Timestamp: time.Now(),
	}
}
