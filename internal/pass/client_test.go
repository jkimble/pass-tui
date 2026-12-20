package pass

import "testing"

// Fake data only, in the shape `pass-cli item list --output json` returns.
// Never paste real output here.
const fakeItemList = `{
  "items": [
    {
      "id": "item-1",
      "share_id": "share-1",
      "vault_id": "vault-1",
      "state": "Active",
      "flags": [],
      "create_time": "2025-01-02T03:04:05Z",
      "modify_time": "2025-01-02T03:04:05Z",
      "last_use_time": "2025-06-07T08:09:10Z",
      "title": "Example Site",
      "item_type": "Login",
      "some_future_field": {"nested": true}
    }
  ]
}`

func TestParseItems(t *testing.T) {
	items, err := parseItems([]byte(fakeItemList))
	if err != nil {
		t.Fatalf("parseItems: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	it := items[0]
	if it.ItemID != "item-1" || it.ShareID != "share-1" || it.VaultID != "vault-1" {
		t.Errorf("ids = %q %q %q", it.ItemID, it.ShareID, it.VaultID)
	}
	if it.Title != "Example Site" || it.Content.Title != "Example Site" {
		t.Errorf("title = %q, content title = %q", it.Title, it.Content.Title)
	}
	if it.Type != "Login" || it.LastUseTime != "2025-06-07T08:09:10Z" {
		t.Errorf("type = %q, last used = %q", it.Type, it.LastUseTime)
	}
}

// Fake data only, in the shape `pass-cli item view --output json` returns.
const fakeItemView = `{
  "item": {
    "id": "item-1",
    "share_id": "share-1",
    "vault_id": "vault-1",
    "content": {
      "title": "Example Site",
      "note": "fake note",
      "item_uuid": "uuid-1",
      "content": {
        "Login": {
          "email": "someone@example.com",
          "username": "someone",
          "password": "not-a-real-password",
          "urls": ["https://example.com", "https://login.example.com"],
          "totp_uri": "otpauth://totp/Example?secret=FAKE",
          "passkeys": [],
          "autofill_urls": []
        }
      },
      "extra_fields": [],
      "platform_specific": {"android": {"allowed_apps": []}},
      "custom_icon": null
    },
    "state": "Active",
    "flags": [],
    "create_time": "2025-01-02T03:04:05Z",
    "modify_time": "2025-01-02T03:04:05Z",
    "last_use_time": "2025-06-07T08:09:10Z",
    "pinned": false
  },
  "attachments": []
}`

func TestParseView(t *testing.T) {
	it, err := parseView([]byte(fakeItemView))
	if err != nil {
		t.Fatalf("parseView: %v", err)
	}
	if !it.Loaded || it.ItemID != "item-1" || it.ShareID != "share-1" {
		t.Errorf("loaded = %v, ids = %q %q", it.Loaded, it.ItemID, it.ShareID)
	}
	if it.Content.Title != "Example Site" || it.Content.Note != "fake note" {
		t.Errorf("title = %q, note = %q", it.Content.Title, it.Content.Note)
	}
	l := it.Content.Content.Login
	if l == nil {
		t.Fatal("login is nil")
	}
	if l.Email != "someone@example.com" || l.Username != "someone" || l.Password != "not-a-real-password" {
		t.Errorf("login = %+v", l)
	}
	if l.URL() != "https://example.com" || len(l.URLs) != 2 {
		t.Errorf("urls = %v", l.URLs)
	}
	if l.TotpURI == "" {
		t.Error("totp uri is empty")
	}
}

func TestParseViewNonLogin(t *testing.T) {
	it, err := parseView([]byte(`{"item": {"id": "n1", "content": {"title": "A note", "content": {"Note": null}}}}`))
	if err != nil {
		t.Fatalf("parseView: %v", err)
	}
	if it.Content.Content.Login != nil {
		t.Error("expected no login for a note item")
	}
}

func TestParseTOTP(t *testing.T) {
	cases := map[string]string{
		`{"code": "123456"}`:                 "123456",
		`{"totp": {"token": "87654321"}}`:    "87654321",
		`[{"field": "x", "code": "000111"}]`: "000111",
		"654321\n":                           "654321",
	}
	for in, want := range cases {
		got, err := parseTOTP([]byte(in))
		if err != nil || got.Code != want {
			t.Errorf("parseTOTP(%q) = %q, %v; want %q", in, got.Code, err, want)
		}
	}
	if _, err := parseTOTP([]byte(`{"error": "none"}`)); err == nil {
		t.Error("expected an error when there's no code")
	}
}
