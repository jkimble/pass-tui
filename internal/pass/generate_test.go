package pass

import (
	"strings"
	"testing"
)

// The fake pass-cli prints the arguments it was given, so the test can check
// what Pass TUI would send.
func TestGeneratePassphraseArgs(t *testing.T) {
	fakeBinary(t, `echo "$@"`)
	got, err := GeneratePassphrase(GeneratePassphraseOpts{
		Count: 6, Separator: "spaces", Capitalize: true, Numbers: false,
	})
	if err != nil {
		t.Fatalf("GeneratePassphrase: %v", err)
	}
	want := "password generate passphrase --count=6 --separator=spaces --capitalize=true --numbers=false"
	if got != want {
		t.Errorf("args = %q\nwant   %q", got, want)
	}
}

func TestGenerateRandomArgs(t *testing.T) {
	fakeBinary(t, `echo "$@"`)
	got, err := GenerateRandom(GenerateRandomOpts{Length: 24, Numbers: true, Symbols: false, Uppercase: true})
	if err != nil {
		t.Fatalf("GenerateRandom: %v", err)
	}
	if !strings.Contains(got, "--length=24") || !strings.Contains(got, "--symbols=false") {
		t.Errorf("args = %q", got)
	}
}
