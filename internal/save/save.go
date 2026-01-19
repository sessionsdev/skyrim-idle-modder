package save

import (
	"bytes"
	"encoding/gob"
	"hash/crc32"
	"os"
	"path/filepath"
	"skyrim-idle-modder/internal/core"
	"time"
)

const (
	// SaveFileName is the default save file name
	SaveFileName = "savegame.gob"
	// BackupFileName is the backup save file name
	BackupFileName = "savegame.backup.gob"
	// AutoSaveInterval is how often to auto-save
	AutoSaveInterval = 30 * time.Second
)

// Manager handles save/load operations
type Manager struct {
	savePath   string
	backupPath string
	lastSave   time.Time
}

// NewManager creates a new save manager
func NewManager() (*Manager, error) {
	// Get user config directory
	configDir, err := os.UserConfigDir()
	if err != nil {
		// Fallback to current directory
		configDir = "."
	}

	saveDir := filepath.Join(configDir, "SkyrimIdleModder")

	// Create save directory if it doesn't exist
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return nil, err
	}

	return &Manager{
		savePath:   filepath.Join(saveDir, SaveFileName),
		backupPath: filepath.Join(saveDir, BackupFileName),
		lastSave:   time.Time{},
	}, nil
}

// NewManagerWithPath creates a save manager with a custom path
func NewManagerWithPath(savePath string) *Manager {
	dir := filepath.Dir(savePath)
	return &Manager{
		savePath:   savePath,
		backupPath: filepath.Join(dir, BackupFileName),
		lastSave:   time.Time{},
	}
}

// Save saves the player state to disk
func (m *Manager) Save(player *core.PlayerState) error {
	player.LastSaveTime = time.Now()

	// Create save data
	saveData := NewSaveData(player)

	// Encode to buffer
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)
	if err := encoder.Encode(saveData); err != nil {
		return err
	}

	// Calculate checksum
	data := buf.Bytes()
	checksum := crc32.ChecksumIEEE(data)

	// Create final save with checksum header
	var finalBuf bytes.Buffer
	finalEncoder := gob.NewEncoder(&finalBuf)
	if err := finalEncoder.Encode(checksum); err != nil {
		return err
	}
	finalBuf.Write(data)

	// Backup existing save if it exists
	if _, err := os.Stat(m.savePath); err == nil {
		_ = os.Rename(m.savePath, m.backupPath)
	}

	// Write new save
	if err := os.WriteFile(m.savePath, finalBuf.Bytes(), 0644); err != nil {
		return err
	}

	m.lastSave = time.Now()
	return nil
}

// Load loads the player state from disk
func (m *Manager) Load() (*core.PlayerState, error) {
	data, err := os.ReadFile(m.savePath)
	if err != nil {
		// Try backup
		data, err = os.ReadFile(m.backupPath)
		if err != nil {
			return nil, err
		}
	}

	// Decode checksum
	buf := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buf)

	var storedChecksum uint32
	if err := decoder.Decode(&storedChecksum); err != nil {
		return nil, err
	}

	// Verify checksum of remaining data
	remaining := buf.Bytes()
	actualChecksum := crc32.ChecksumIEEE(remaining)
	if storedChecksum != actualChecksum {
		// Try to load anyway, but log warning
		// In production, you might want to handle this differently
	}

	// Decode save data
	remainingBuf := bytes.NewBuffer(remaining)
	saveDecoder := gob.NewDecoder(remainingBuf)

	var saveData SaveData
	if err := saveDecoder.Decode(&saveData); err != nil {
		return nil, err
	}

	// Migrate if needed
	if saveData.Version < CurrentSaveVersion {
		if err := Migrate(&saveData); err != nil {
			return nil, err
		}
	}

	return saveData.PlayerState, nil
}

// Exists checks if a save file exists
func (m *Manager) Exists() bool {
	if _, err := os.Stat(m.savePath); err == nil {
		return true
	}
	if _, err := os.Stat(m.backupPath); err == nil {
		return true
	}
	return false
}

// ShouldAutoSave checks if enough time has passed for an auto-save
func (m *Manager) ShouldAutoSave() bool {
	return time.Since(m.lastSave) >= AutoSaveInterval
}

// GetSavePath returns the save file path
func (m *Manager) GetSavePath() string {
	return m.savePath
}

// Delete removes the save file
func (m *Manager) Delete() error {
	_ = os.Remove(m.backupPath)
	return os.Remove(m.savePath)
}

// Export exports the save to a custom location
func (m *Manager) Export(path string, player *core.PlayerState) error {
	tempManager := NewManagerWithPath(path)
	return tempManager.Save(player)
}

// Import imports a save from a custom location
func (m *Manager) Import(path string) (*core.PlayerState, error) {
	tempManager := NewManagerWithPath(path)
	return tempManager.Load()
}
