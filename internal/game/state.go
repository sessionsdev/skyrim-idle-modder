package game

// Screen represents the current screen being displayed
type Screen int

const (
	ScreenMain Screen = iota
	ScreenUpgrades
	ScreenPrestige
	ScreenAchievements
	ScreenSettings
)

// GamePhase represents the overall game state
type GamePhase int

const (
	PhaseLoading GamePhase = iota
	PhasePlaying
	PhasePaused
	PhaseOfflineReward // Showing offline progress
)

// State manages the game's screen and phase state
type State struct {
	CurrentScreen Screen
	CurrentPhase  GamePhase
	PreviousScreen Screen
}

// NewState creates a new game state
func NewState() *State {
	return &State{
		CurrentScreen:  ScreenMain,
		CurrentPhase:   PhaseLoading,
		PreviousScreen: ScreenMain,
	}
}

// SetScreen changes the current screen
func (s *State) SetScreen(screen Screen) {
	s.PreviousScreen = s.CurrentScreen
	s.CurrentScreen = screen
}

// GoBack returns to the previous screen
func (s *State) GoBack() {
	s.CurrentScreen, s.PreviousScreen = s.PreviousScreen, s.CurrentScreen
}

// SetPhase changes the current phase
func (s *State) SetPhase(phase GamePhase) {
	s.CurrentPhase = phase
}

// IsPlaying returns true if the game is in playing phase
func (s *State) IsPlaying() bool {
	return s.CurrentPhase == PhasePlaying
}
