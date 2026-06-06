// Package config loads and validates the termplay YAML configuration.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the top-level configuration loaded from YAML.
type Config struct {
	Library     []LibrarySource   `yaml:"library"`
	Theme       string            `yaml:"theme"`
	KeyBindings map[string]string `yaml:"keybindings"`
	Player      PlayerConfig      `yaml:"player"`
	Scanner     ScannerConfig     `yaml:"scanner"`
}

// LibrarySource is a single music root the scanner should walk.
type LibrarySource struct {
	// Path may be a relative or absolute filesystem path, or start with "~".
	Path string `yaml:"path"`
	// MaxDepth limits recursion depth. 0 means unlimited.
	MaxDepth int `yaml:"max_depth"`
	// MaxFileSizeBytes skips files larger than this. 0 means default.
	MaxFileSizeBytes int64 `yaml:"max_file_size_bytes"`
}

// PlayerConfig configures the mpv backend.
type PlayerConfig struct {
	MpvPath   string   `yaml:"mpv_path"`
	Volume    int      `yaml:"volume"`
	ExtraArgs []string `yaml:"extra_args"`
}

// ScannerConfig configures the library scanner.
type ScannerConfig struct {
	// MaxFileSizeBytes is the default cap when a LibrarySource doesn't set one.
	MaxFileSizeBytes int64 `yaml:"max_file_size_bytes"`
	// FollowSymlinks walks into symlinked directories.
	FollowSymlinks bool `yaml:"follow_symlinks"`
}

// defaultConfig returns a Config pre-populated with sensible defaults.
func defaultConfig() Config {
	return Config{
		Theme:   "default",
		Library: []LibrarySource{},
		KeyBindings: map[string]string{
			"toggle_pause":        "space",
			"next":                "n",
			"previous":            "p",
			"volume_up":           ">",
			"volume_down":         "<",
			"seek_forward":        "right",
			"seek_backward":       "left",
			"seek_forward_long":   "shift+right",
			"seek_backward_long":  "shift+left",
			"search":              "/",
			"play_selected":       "enter",
			"add_to_queue":        "a",
			"switch_view":         "tab",
			"toggle_shuffle":      "s",
			"cycle_repeat":        "r",
			"help":                "?",
			"quit":                "q",
		},
		Player: PlayerConfig{
			MpvPath: "mpv",
			Volume:  80,
		},
		Scanner: ScannerConfig{
			MaxFileSizeBytes: 200 * 1024 * 1024, // 200 MiB
			FollowSymlinks:   false,
		},
	}
}

// Load reads, parses, and validates a config file at the given path.
// An empty path triggers loading the user config from the platform's
// default location, creating it on first run.
func Load(path string) (*Config, error) {
	if path == "" {
		defaultPath, err := defaultConfigPath()
		if err != nil {
			return nil, err
		}
		path = defaultPath
	}

	cfg := defaultConfig()

	if _, err := os.Stat(path); err == nil {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config %q: %w", path, err)
		}
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			return nil, fmt.Errorf("parse config %q: %w", path, err)
		}
		// Re-apply defaults for any unset keybinding so downstream code can
		// rely on every action having a binding.
		defs := defaultConfig()
		if cfg.KeyBindings == nil {
			cfg.KeyBindings = defs.KeyBindings
		} else {
			for k, v := range defs.KeyBindings {
				if _, ok := cfg.KeyBindings[k]; !ok {
					cfg.KeyBindings[k] = v
				}
			}
		}
		if cfg.Player.MpvPath == "" {
			cfg.Player.MpvPath = defs.Player.MpvPath
		}
		if cfg.Player.Volume == 0 {
			cfg.Player.Volume = defs.Player.Volume
		}
		if cfg.Theme == "" {
			cfg.Theme = defs.Theme
		}
		if cfg.Scanner.MaxFileSizeBytes == 0 {
			cfg.Scanner.MaxFileSizeBytes = defs.Scanner.MaxFileSizeBytes
		}
	}

	if err := cfg.expandPaths(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// expandPaths resolves "~" prefixes and relative paths on library entries.
func (c *Config) expandPaths() error {
	home, _ := os.UserHomeDir()
	for i, src := range c.Library {
		expanded, err := expandHome(src.Path, home)
		if err != nil {
			return fmt.Errorf("library[%d].path: %w", i, err)
		}
		abs, err := filepath.Abs(expanded)
		if err != nil {
			return fmt.Errorf("library[%d].path abs: %w", i, err)
		}
		c.Library[i].Path = abs
	}
	return nil
}

func expandHome(p, home string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("empty path")
	}
	if p == "~" {
		if home == "" {
			return "", fmt.Errorf("cannot expand ~ without home directory")
		}
		return home, nil
	}
	if strings.HasPrefix(p, "~/") {
		if home == "" {
			return "", fmt.Errorf("cannot expand ~ without home directory")
		}
		return filepath.Join(home, p[2:]), nil
	}
	return p, nil
}

// WriteExample writes a human-readable example config to dst, creating
// intermediate directories as needed.
func WriteExample(dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	example := defaultConfig()
	example.Library = []LibrarySource{
		{Path: "~/Music"},
	}
	raw, err := yaml.Marshal(example)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, raw, 0o644)
}
