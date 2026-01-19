package save

import "errors"

// MigrationFunc is a function that migrates save data from one version to the next
type MigrationFunc func(*SaveData) error

// migrations maps version numbers to migration functions
// Each function migrates from version N to version N+1
var migrations = map[int]MigrationFunc{
	// Example: migrating from version 1 to 2
	// 1: migrateV1ToV2,
}

// Migrate applies all necessary migrations to bring save data to current version
func Migrate(data *SaveData) error {
	for data.Version < CurrentSaveVersion {
		migrationFunc, ok := migrations[data.Version]
		if !ok {
			return errors.New("no migration path found for save version")
		}

		if err := migrationFunc(data); err != nil {
			return err
		}

		data.Version++
	}

	if data.PlayerState != nil {
		data.PlayerState.SaveVersion = CurrentSaveVersion
	}

	return nil
}

// Example migration function (for future use):
// func migrateV1ToV2(data *SaveData) error {
//     // Add new fields with default values
//     // Transform existing data as needed
//     return nil
// }
