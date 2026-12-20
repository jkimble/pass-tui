package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jkimble/pass-tui/internal/pass"
)

// Fake data only. Commands that would run pass-cli are never run.

func typeText(t *testing.T, m Model, s string) Model {
	t.Helper()
	for _, r := range s {
		next, _ := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = next.(Model)
	}
	return m
}

func openKind(t *testing.T, choice int) Model {
	t.Helper()
	m := NewModel()
	m.screen = screenItemList
	m.currentVault = pass.Vault{Name: "Social"}
	m, _ = press(t, m, "n")
	m.newItemCursor = choice
	m, _ = press(t, m, "enter")
	if m.screen != screenItemFormCreate {
		t.Fatalf("screen = %v, want the item form", m.screen)
	}
	return m
}

func TestCreditCardForm(t *testing.T) {
	m := openKind(t, 2)
	if m.itemForm.kind.name != "Credit card" {
		t.Fatalf("kind = %q", m.itemForm.kind.name)
	}
	m = typeText(t, m, "Fake card")
	m, _ = press(t, m, "tab", "tab") // skip cardholder
	m = typeText(t, m, "4111111111111111")
	m, _ = press(t, m, "tab")
	m = typeText(t, m, "2030-13") // bad month

	m.itemForm.cursor = len(m.itemForm.inputs) // Create
	m, cmd := press(t, m, "enter")
	if cmd != nil || !strings.Contains(m.errMsg, "2030-01") {
		t.Fatalf("a bad expiry should be refused; err = %q", m.errMsg)
	}

	m.itemForm.inputs[3].SetValue("2030-12")
	values := map[string]string{}
	for i, s := range m.itemForm.kind.fields {
		values[s.key] = m.itemForm.value(i + 1)
	}
	tmpl := buildTemplate(m.itemForm.kind, "Fake card", values)
	if tmpl["number"] != "4111111111111111" || tmpl["expiration_date"] != "2030-12" || tmpl["title"] != "Fake card" {
		t.Errorf("template = %v", tmpl)
	}
	if tmpl["cvv"] != nil || tmpl["cardholder_name"] != nil {
		t.Errorf("empty fields should stay null: %v", tmpl)
	}
	if creditCardKind.template["number"] != nil {
		t.Error("filling a template mustn't change the shared default")
	}
	if !strings.Contains(m.viewItemForm(), "••••") {
		t.Error("the card number should be typed as dots")
	}

	m, cmd = press(t, m, "enter")
	if m.screen != screenLoading || cmd == nil {
		t.Error("a valid card should be created")
	}
}

func TestWifiChoiceAndSSHKey(t *testing.T) {
	m := openKind(t, 3)
	m.itemForm.cursor = 3 // Security
	if m.itemForm.value(3) != "wpa2" {
		t.Fatalf("default security = %q", m.itemForm.value(3))
	}
	m, _ = press(t, m, "right")
	if m.itemForm.value(3) != "wpa3" {
		t.Errorf("→ should pick the next choice, got %q", m.itemForm.value(3))
	}
	m, _ = press(t, m, "left", "left")
	if m.itemForm.value(3) != "open" {
		t.Errorf("← should wrap around, got %q", m.itemForm.value(3))
	}

	k := openKind(t, 5)
	k = typeText(t, k, "Laptop key")
	k.itemForm.cursor = len(k.itemForm.inputs)
	k, cmd := press(t, k, "enter")
	if k.screen != screenLoading || cmd == nil {
		t.Error("an SSH key with a title should be generated")
	}
}

func fakeCard() pass.Item {
	it := pass.Item{ItemID: "card-1", Type: "CreditCard", Loaded: true}
	it.Content.Title = "Fake card"
	it.Content.Content.Kind = "CreditCard"
	it.Content.Content.Fields = []pass.Field{
		{Key: "cardholder_name", Label: "Cardholder name", Value: "Some One"},
		{Key: "number", Label: "Number", Value: "4111111111111111", Secret: true},
	}
	it.Content.ExtraFields = []pass.Field{{Key: "k", Label: "Recovery", Value: "line one\nline two"}}
	return it
}

func TestOtherTypeDetails(t *testing.T) {
	it := fakeCard()
	hidden := itemFields(it, false, "", 0)
	if strings.Contains(hidden, "4111") || !strings.Contains(hidden, "Some One") {
		t.Errorf("the number should be hidden until revealed:\n%s", hidden)
	}
	shown := itemFields(it, true, "", 0)
	if !strings.Contains(shown, "4111111111111111") || !strings.Contains(shown, "line two") {
		t.Errorf("revealed view:\n%s", shown)
	}
	pane := itemFields(it, true, "", 50)
	if strings.Contains(pane, "line two") {
		t.Error("the narrow pane should show only the first line")
	}

	m := NewModel()
	m.screen = screenItemDetail
	m.items = []pass.Item{it}
	m.applyItemFilter()
	m, cmd := press(t, m, "c")
	if cmd == nil || m.errMsg != "" {
		t.Errorf("c should copy the card number; err = %q", m.errMsg)
	}

	note := pass.Item{ItemID: "n", Loaded: true}
	note.Content.Content.Kind = "Note"
	m.items = []pass.Item{note}
	m, cmd = press(t, m, "c")
	if cmd != nil || m.errMsg == "" {
		t.Error("a note has nothing secret to copy")
	}
}

func TestCardFieldsFormatAsYouType(t *testing.T) {
	m := openKind(t, 2)
	m.itemForm.cursor = 2 // Number
	m.itemForm.focus()
	m = typeText(t, m, "4111 1111-1111abc1111222233334444")
	if got := m.itemForm.value(2); got != "4111111111111111222" {
		t.Errorf("number = %q, want digits only, at most 19", got)
	}

	m.itemForm.cursor = 3 // Expires
	m.itemForm.focus()
	m = typeText(t, m, "203")
	if got := m.itemForm.value(3); got != "203" {
		t.Errorf("expiry = %q", got)
	}
	m = typeText(t, m, "012999")
	if got := m.itemForm.value(3); got != "2030-12" {
		t.Errorf("expiry = %q, want 2030-12 with the hyphen added", got)
	}
	m, _ = press(t, m, "backspace", "backspace")
	if got := m.itemForm.value(3); got != "2030" {
		t.Errorf("after deleting the month: %q, want 2030", got)
	}

	m.itemForm.cursor = 4 // CVV
	m.itemForm.focus()
	next, _ := m.Update(tea.PasteMsg{Content: "12 345"})
	m = next.(Model)
	if got := m.itemForm.value(4); got != "1234" {
		t.Errorf("pasted CVV = %q, want 1234", got)
	}

	// Too short to be a card number.
	m.itemForm.inputs[0].SetValue("Fake card")
	m.itemForm.inputs[2].SetValue("4111")
	m.itemForm.inputs[3].SetValue("")
	m.itemForm.cursor = len(m.itemForm.inputs)
	m, cmd := press(t, m, "enter")
	if cmd != nil || !strings.Contains(m.errMsg, "12 to 19 digits") {
		t.Errorf("a 4-digit card number should be refused; err = %q", m.errMsg)
	}
}
