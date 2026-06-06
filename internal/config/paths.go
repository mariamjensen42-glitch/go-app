package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// ConfigPath returns the user-level config file path, e.g.
//   - Linux:   $XDG_CONFIG_HOME/termplay/config.yaml (default ~/.config)
//   - macOS:   ~/Library/Application Support/termplay/config.yaml
//   - Windows: %APPDATA%\termplay\config.yaml
func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

// defaultConfigPath is a thin alias used by Load().
func defaultConfigPath() (string, error) { return ConfigPath() }

// ConfigDir returns the user-level configuration directory.
func ConfigDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("APPDATA")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, "AppData", "Roaming")
		}
		return filepath.Join(base, "termplay"), nil
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", "termplay"), nil
	default:
		base := os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".config")
		}
		return filepath.Join(base, "termplay"), nil
	}
}

// DataDir returns the user-level data directory (for caches, indices, etc).
func DataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(base, "termplay"), nil
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", "termplay"), nil
	default:
		base := os.Getenv("XDG_DATA_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".local", "share")
		}
		return filepath.Join(base, "termplay"), nil
	}
}

// CacheDir returns the user-level cache directory.
func CacheDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		d, err := DataDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(d, "cache"), nil
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Caches", "termplay"), nil
	default:
		base := os.Getenv("XDG_CACHE_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".cache")
		}
		return filepath.Join(base, "termplay"), nil
	}
}

// EnsureDirs creates the config / data / cache directories if missing.
func EnsureDirs() error {
	for _, fn := range []func() (string, error){ConfigDir, DataDir, CacheDir} {
		d, err := fn()
		if err != nil {
			return fmt.Errorf("resolve dir: %w", err)
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			return fmt.Errorf("mkdir %q: %w", d, err)
		}
	}
	return nil
}
