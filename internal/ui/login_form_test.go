package ui

import (
	"testing"

	"github.com/jkimble/pass-tui/internal/pass"
)

// Fake data only.
func fakeLogin() pass.Item {
	it := pass.Item{ItemID: "item-1", ShareID: "share-1", Loaded: true}
	it.Content.Title = "Example Site"
	it.Content.Content.Login = &pass.LoginContent{
		Username: "someone",
		Email:    "someone@example.com",
		Password: "not-a-real-password",
		URLs:     []string{"https://example.com"},
	}
	return it
}

func TestEditFormHasNoPassword(t *testing.T) {
	f := newLoginForm(fakeLogin(), true)
	for _, n := range f.names {
		if n == "password" {
			t.Fatal("edit form shouldn't have a password field")
		}
	}
	for i := range f.fields {
		if f.fields[i].Value() == "not-a-real-password" {
			t.Fatal("edit form shouldn't hold the password")
		}
	}
}

func TestCreateFormHasPassword(t *testing.T) {
	f := newLoginForm(pass.Item{}, false)
	found := false
	for _, n := range f.names {
		found = found || n == "password"
	}
	if !found {
		t.Fatal("create form needs a password field")
	}
}

func TestChangedSendsOnlyEdits(t *testing.T) {
	f := newLoginForm(fakeLogin(), true)
	if got := f.changed(); len(got) != 0 {
		t.Fatalf("nothing edited, got %v", got)
	}
	for i, n := range f.names {
		switch n {
		case "username":
			f.fields[i].SetValue("someone-else")
		case "url":
			f.fields[i].SetValue("") // clearing isn't sent
		}
	}
	got := f.changed()
	if len(got) != 1 || got["username"] != "someone-else" {
		t.Fatalf("changed() = %v, want only the new username", got)
	}
}

func TestUpdateRefusesPassword(t *testing.T) {
	if err := pass.UpdateLogin("s", "i", map[string]string{"password": "x"}); err == nil {
		t.Fatal("UpdateLogin should refuse to send a password")
	}
}
