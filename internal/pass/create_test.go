package pass

import (
	"encoding/json"
	"strings"
	"testing"
)

// Fake data only.
func TestLoginTemplateJSON(t *testing.T) {
	data, err := loginTemplateJSON(CreateLoginOpts{
		VaultName: "Fake Vault",
		Title:     "Example Site",
		Username:  "someone",
		Password:  "not-a-real-password",
		URL:       "https://example.com",
	})
	if err != nil {
		t.Fatalf("loginTemplateJSON: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("output isn't JSON: %v", err)
	}
	// Same keys as `pass-cli item create login --get-template`.
	for _, k := range []string{"title", "username", "email", "password", "totp_uri", "urls", "extra_fields"} {
		if _, ok := got[k]; !ok {
			t.Errorf("missing key %q", k)
		}
	}
	if got["title"] != "Example Site" || got["username"] != "someone" || got["password"] != "not-a-real-password" {
		t.Errorf("wrong values: %v", got)
	}
	if got["email"] != nil || got["totp_uri"] != nil {
		t.Errorf("empty fields should be null: %v", got)
	}
	urls, _ := got["urls"].([]any)
	if len(urls) != 1 || urls[0] != "https://example.com" {
		t.Errorf("urls = %v", got["urls"])
	}
	if strings.Contains(string(data), "Fake Vault") {
		t.Error("the vault name belongs in a flag, not the template")
	}
}

func TestStrength(t *testing.T) {
	cases := map[string]string{
		RandomStrength("abc"):                      "Weak",
		RandomStrength("Abcdefgh1234!@#$xyzQRSTU"): "Strong",
		PassphraseStrength(3):                      "Weak",
		PassphraseStrength(5):                      "Good",
		PassphraseStrength(7):                      "Strong",
		RandomStrength(""):                         "Weak",
	}
	for got, want := range cases {
		if !strings.HasPrefix(got, want) {
			t.Errorf("got %q, want it to start with %q", got, want)
		}
	}
}
