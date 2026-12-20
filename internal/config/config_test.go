package config

import (
	"os"
	"testing"
)

func useTempDir(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	old := dir
	dir = func() (string, error) { return d + "/pass-tui", nil }
	t.Cleanup(func() { dir = old })
	return d
}

func TestLoadMissingFileGivesDefaults(t *testing.T) {
	useTempDir(t)
	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Mouse != nil {
		t.Error("mouse should be unset until the first-run question is answered")
	}
}

func TestSaveAndLoad(t *testing.T) {
	useTempDir(t)
	on := true
	if err := Save(Config{Mouse: &on}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Mouse == nil || !*c.Mouse {
		t.Errorf("mouse = %v, want true", c.Mouse)
	}
	p, _ := Path()
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file permissions = %o, want 600", perm)
	}
}

func TestLoadBadFile(t *testing.T) {
	useTempDir(t)
	p, _ := Path()
	_ = Save(Config{})
	if err := os.WriteFile(p, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Error("expected an error for a broken settings file")
	}
}

func TestDefaultsAndFallbacks(t *testing.T) {
	var c Config
	if c.PasswordLen() != DefaultPasswordLength || c.ClipboardSecs() != DefaultClipboardSeconds || c.SortOrder() != SortName {
		t.Errorf("zero config should give the defaults: %d %d %s", c.PasswordLen(), c.ClipboardSecs(), c.SortOrder())
	}
	c = Config{PasswordLength: 4, ClipboardSeconds: 100000, Sort: "sideways"}
	if c.PasswordLen() != DefaultPasswordLength || c.ClipboardSecs() != DefaultClipboardSeconds || c.SortOrder() != SortName {
		t.Error("bad values should fall back to the defaults")
	}
	c = Config{PasswordLength: 32, ClipboardSeconds: 60, Sort: SortRecent}
	if c.PasswordLen() != 32 || c.ClipboardSecs() != 60 || c.SortOrder() != SortRecent {
		t.Error("good values should be kept")
	}
}

func TestNext(t *testing.T) {
	if Next(PasswordLengths, 24) != 32 || Next(PasswordLengths, 64) != 16 || Next(PasswordLengths, 25) != 32 {
		t.Error("Next should step through the choices and wrap")
	}
	if Prev(PasswordLengths, 24) != 20 || Prev(PasswordLengths, 16) != 64 || Prev(PasswordLengths, 25) != 24 {
		t.Error("Prev should step back through the choices and wrap")
	}
}
