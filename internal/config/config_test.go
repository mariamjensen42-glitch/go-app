package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsWhenNoFile(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(filepath.Join(dir, "missing.yaml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Theme != "default" {
		t.Errorf("theme = %q, want default", cfg.Theme)
	}
	if cfg.Player.MpvPath != "mpv" {
		t.Errorf("mpv_path = %q, want mpv", cfg.Player.MpvPath)
	}
	if cfg.Player.Volume != 80 {
		t.Errorf("volume = %d, want 80", cfg.Player.Volume)
	}
	if cfg.Scanner.MaxFileSizeBytes == 0 {
		t.Error("scanner max file size should default to non-zero")
	}
	if got := cfg.KeyBindings["toggle_pause"]; got != "space" {
		t.Errorf("toggle_pause = %q, want space", got)
	}
}

func TestLoadOverridesAndExpandsHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := []byte(`
theme: solarized
library:
  - path: "~/Music"
    max_depth: 3
player:
  volume: 60
  extra_args: ["--quiet"]
keybindings:
  toggle_pause: "p"
`)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Theme != "solarized" {
		t.Errorf("theme = %q, want solarized", cfg.Theme)
	}
	if cfg.Player.Volume != 60 {
		t.Errorf("volume = %d, want 60", cfg.Player.Volume)
	}
	if len(cfg.Player.ExtraArgs) != 1 || cfg.Player.ExtraArgs[0] != "--quiet" {
		t.Errorf("extra_args = %v", cfg.Player.ExtraArgs)
	}
	if len(cfg.Library) != 1 {
		t.Fatalf("library len = %d", len(cfg.Library))
	}
	want := filepath.Join(home, "Music")
	if cfg.Library[0].Path != want {
		t.Errorf("library[0].Path = %q, want %q", cfg.Library[0].Path, want)
	}
	if cfg.Library[0].MaxDepth != 3 {
		t.Errorf("max_depth = %d, want 3", cfg.Library[0].MaxDepth)
	}
	if cfg.KeyBindings["toggle_pause"] != "p" {
		t.Errorf("toggle_pause = %q, want p", cfg.KeyBindings["toggle_pause"])
	}
	// Untouched keybinding should keep default
	if cfg.KeyBindings["next"] != "n" {
		t.Errorf("next = %q, want n", cfg.KeyBindings["next"])
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(path, []byte("theme: [unclosed"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error parsing invalid YAML")
	}
}

func TestWriteExample(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "sub", "example.yaml")
	if err := WriteExample(dst); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dst); err != nil {
		t.Fatalf("example not written: %v", err)
	}
	cfg, err := Load(dst)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if len(cfg.Library) != 1 {
		t.Errorf("example library len = %d, want 1", len(cfg.Library))
	}
}

func TestExpandHome(t *testing.T) {
	cases := []struct {
		in, home, want string
		wantErr        bool
	}{
		{"~/Music", "/home/u", "/home/u/Music", false},
		{"~", "/home/u", "/home/u", false},
		{"/abs/path", "/home/u", "/abs/path", false},
		{"rel/path", "/home/u", "rel/path", false},
		{"~", "", "", true},
	}
	for _, c := range cases {
		got, err := expandHome(c.in, c.home)
		if (err != nil) != c.wantErr {
			t.Errorf("expandHome(%q) err=%v wantErr=%v", c.in, err, c.wantErr)
		}
		if !c.wantErr && got != c.want {
			t.Errorf("expandHome(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
