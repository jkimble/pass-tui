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

// Config is the saved settings file. Zero values mean "use the default".
type Config struct {
	// Mouse is nil until you've answered the first-run question.
	Mouse *bool `json:"mouse,omitempty"`

	// PasswordLength is the starting length in the password generator.
	PasswordLength int `json:"password_length,omitempty"`

	// ClipboardSeconds is how long a copied password or TOTP code stays on
	// the clipboard.
	ClipboardSeconds int `json:"clipboard_seconds,omitempty"`

	// Sort is how item lists are ordered: SortName or SortRecent.
	Sort string `json:"sort,omitempty"`
}

const (
	SortName   = "name"   // A to Z
	SortRecent = "recent" // last used first

	DefaultPasswordLength   = 24
	DefaultClipboardSeconds = 30
)

// Choices offered in Settings.
var (
	PasswordLengths  = []int{16, 20, 24, 32, 40, 64}
	ClipboardChoices = []int{10, 20, 30, 45, 60, 90}
)

// PasswordLen gives the generator's starting length, falling back to the
// default for missing or unreasonable values.
func (c Config) PasswordLen() int {
	if c.PasswordLength < 8 || c.PasswordLength > 128 {
		return DefaultPasswordLength
	}
	return c.PasswordLength
}

// ClipboardSecs gives how long copied secrets stay on the clipboard, falling
// back to the default for missing or unreasonable values.
func (c Config) ClipboardSecs() int {
	if c.ClipboardSeconds < 5 || c.ClipboardSeconds > 600 {
		return DefaultClipboardSeconds
	}
	return c.ClipboardSeconds
}

// SortOrder gives the item list order, SortName unless set to SortRecent.
func (c Config) SortOrder() string {
	if c.Sort == SortRecent {
		return SortRecent
	}
	return SortName
}

// Next returns the choice after current in choices, wrapping around. A value
// that isn't one of the choices moves to the first one above it.
func Next(choices []int, current int) int {
	for _, v := range choices {
		if v > current {
			return v
		}
	}
	return choices[0]
}

// Prev returns the choice before current in choices, wrapping around. A
// value that isn't one of the choices moves to the first one below it.
func Prev(choices []int, current int) int {
	for i := len(choices) - 1; i >= 0; i-- {
		if choices[i] < current {
			return choices[i]
		}
	}
	return choices[len(choices)-1]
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
