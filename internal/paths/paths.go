package paths

import (
	"os"
	"path/filepath"
	"runtime"
)

// GetUserDataDir returns the appropriate user data directory based on the OS
func GetUserDataDir() (string, error) {
	var baseDir string

	switch runtime.GOOS {
	case "windows":
		baseDir = os.Getenv("APPDATA")
		if baseDir == "" {
			return "", os.ErrNotExist
		}
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		baseDir = filepath.Join(home, "Library", "Application Support")
	default: // linux and other unix-like systems
		// Follow XDG Base Directory specification
		baseDir = os.Getenv("XDG_DATA_HOME")
		if baseDir == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			baseDir = filepath.Join(home, ".local", "share")
		}
	}

	appDataDir := filepath.Join(baseDir, "e621search")

	// Create directory if it doesn't exist
	if err := os.MkdirAll(appDataDir, 0755); err != nil {
		return "", err
	}

	return appDataDir, nil
}

// GetDumpsDir returns the directory where database dumps should be stored
func GetDumpsDir() (string, error) {
	dataDir, err := GetUserDataDir()
	if err != nil {
		return "", err
	}

	dumpsDir := filepath.Join(dataDir, "db_dumps")

	// Create directory if it doesn't exist
	if err := os.MkdirAll(dumpsDir, 0755); err != nil {
		return "", err
	}

	return dumpsDir, nil
}

// GetCacheDBPath returns the path to the cache database
func GetCacheDBPath() (string, error) {
	dataDir, err := GetUserDataDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dataDir, "e621_cache.db"), nil
}
