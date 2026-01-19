package save

import (
	"skyrim-idle-modder/internal/core"
)

// CurrentSaveVersion is the current save file version
const CurrentSaveVersion = 1

// SaveData represents the full save file structure
type SaveData struct {
	Version     int
	Checksum    uint32
	PlayerState *core.PlayerState
}

// NewSaveData creates a new save data container
func NewSaveData(player *core.PlayerState) *SaveData {
	player.SaveVersion = CurrentSaveVersion
	return &SaveData{
		Version:     CurrentSaveVersion,
		PlayerState: player,
	}
}
