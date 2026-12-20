// Package config loads and saves Pass TUI's settings. It holds preferences
// only, never Proton Pass data.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Config is the saved settings file.
type Config struct {
	// Mouse is nil until you've answered the first-run question.
	Mouse *bool `json:"mouse,omitempty"`
}

// dir returns the folder settings are kept in: on macOS
// ~/Library/Application Support/pass-tui, on Linux ~/.config/pass-tui.
// It's a variable so tests can use a temporary folder.
var dir = func() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "pass-tui"), nil
}

// Path is where the settings file lives.
func Path() (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}

// Load reads the settings file. A missing file gives the defaults.
func Load() (Config, error) {
	var c Config
	p, err := Path()
	if err != nil {
		return c, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, err
	}
	return c, nil
}

// Save writes the settings file, creating its folder if needed. Only you can
// read or write it.
func Save(c Config) error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0o600)
}
