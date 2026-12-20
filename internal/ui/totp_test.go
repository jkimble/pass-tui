package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jkimble/pass-tui/internal/pass"
)

// Fake data only: no pass-cli is ever run here.

const fakeTOTPURI = "otpauth://totp/Example:alice@example.com?secret=JBSWY3DPEHPK3PXP&issuer=Example"

func TestTOTPPeriod(t *testing.T) {
	cases := []struct {
		uri  string
		want int64
	}{
		{fakeTOTPURI, 30},
		{fakeTOTPURI + "&period=60", 60},
		{"otpauth://totp/x?period=15&secret=AAAA", 15},
		{fakeTOTPURI + "&period=abc", 30},
		{fakeTOTPURI + "&period=0", 30},
		{fakeTOTPURI + "&period=-5", 30},
		{"", 30},
		{"not a uri at all %%%", 30},
		{"::::", 30},
	}
	for _, c := range cases {
		if got := totpPeriod(c.uri); got != c.want {
			t.Errorf("totpPeriod(%q) = %d, want %d", c.uri, got, c.want)
		}
	}
}

func TestTOTPSecondsLeft(t *testing.T) {
	at := func(sec int64) time.Time { return time.Unix(sec, 0) }
	cases := []struct {
		now    int64
		period int64
		want   int64
	}{
		{1_700_000_010, 30, 30}, // mod 30 = 0: a full window is left
		{1_700_000_000, 30, 10}, // mod 30 = 20
		{1_700_000_009, 30, 1},  // mod 30 = 29
		{1_700_000_000, 60, 40}, // mod 60 = 20
	}
	for _, c := range cases {
		if got := totpSecondsLeft(at(c.now), c.period); got != c.want {
			t.Errorf("secondsLeft(%d, %d) = %d, want %d", c.now, c.period, got, c.want)
		}
	}
	if totpWindow(at(1_700_000_009), 30) == totpWindow(at(1_700_000_010), 30) {
		t.Error("window should roll over at a multiple of the period")
	}
}

func TestTOTPCountdownBar(t *testing.T) {
	if got := totpCountdown(30, 30); !strings.Contains(got, "▓▓▓▓▓▓▓▓▓▓ 30s") {
		t.Errorf("full bar = %q", got)
	}
	if got := totpCountdown(12, 30); !strings.Contains(got, "▓▓▓▓░░░░░░ 12s") {
		t.Errorf("12s bar = %q", got)
	}
}

// totpTestModel returns a model on the details screen of a fake login with
// 2FA, a fixed clock, and a fetch counter in place of pass-cli.
func totpTestModel(t *testing.T, now *time.Time) (Model, *int) {
	t.Helper()
	fetches := 0
	oldNow, oldFetch := totpNow, totpFetchCmd
	totpNow = func() time.Time { return *now }
	totpFetchCmd = func(it pass.Item) tea.Cmd {
		fetches++
		return func() tea.Msg { return totpLoadedMsg{itemID: it.ItemID, code: "123456"} }
	}
	t.Cleanup(func() { totpNow, totpFetchCmd = oldNow, oldFetch })

	it := pass.Item{ItemID: "fake-1", ShareID: "share-1", Type: "Login", Loaded: true}
	it.Content.Title = "Example"
	it.Content.Content.Login = &pass.LoginContent{Username: "alice", TotpURI: fakeTOTPURI}

	m := NewModel()
	m.items = []pass.Item{it}
	m.itemsFiltered = []int{0}
	m.screen = screenItemList
	next, _ := m.afterView(it, viewDetail)
	return next.(Model), &fetches
}

func TestTOTPFetchesOnOpen(t *testing.T) {
	now := time.Unix(1_700_000_010, 0)
	m, fetches := totpTestModel(t, &now)
	if m.screen != screenItemDetail {
		t.Fatalf("screen = %v", m.screen)
	}
	if *fetches != 1 {
		t.Errorf("fetches on open = %d, want 1", *fetches)
	}
	if !m.totp.ticking {
		t.Error("tick loop should be running")
	}
}

func TestTOTPRolloverFetchesOnce(t *testing.T) {
	now := time.Unix(1_700_000_010, 0) // start of a window
	m, fetches := totpTestModel(t, &now)
	tick := totpTickMsg{itemID: "fake-1", gen: m.totp.gen}

	// Ticks inside the same window don't fetch.
	for i := 0; i < 29; i++ {
		now = now.Add(time.Second)
		var cmd tea.Cmd
		m, cmd = m.handleTOTPTick(tick)
		if cmd == nil {
			t.Fatal("loop stopped early")
		}
	}
	if *fetches != 1 {
		t.Fatalf("fetches within a window = %d, want 1", *fetches)
	}

	// Rolling over fetches exactly once, however many ticks arrive.
	now = now.Add(time.Second)
	m, _ = m.handleTOTPTick(tick)
	m, _ = m.handleTOTPTick(tick)
	now = now.Add(time.Second)
	m, _ = m.handleTOTPTick(tick)
	if *fetches != 2 {
		t.Errorf("fetches after rollover = %d, want 2", *fetches)
	}
}

func TestTOTPStaleTickIgnored(t *testing.T) {
	now := time.Unix(1_700_000_010, 0)
	m, fetches := totpTestModel(t, &now)
	stale := totpTickMsg{itemID: "fake-1", gen: m.totp.gen}

	// Leave and come back: a new loop starts with a new generation.
	m.screen = screenItemList
	next, _ := m.afterView(m.items[0], viewDetail)
	m = next.(Model)
	if m.totp.gen == stale.gen {
		t.Fatal("reopening should start a new generation")
	}
	before := *fetches

	now = now.Add(time.Minute) // even across a rollover
	m2, cmd := m.handleTOTPTick(stale)
	if cmd != nil {
		t.Error("stale tick should not schedule another tick")
	}
	if *fetches != before {
		t.Error("stale tick should not fetch")
	}
	if !m2.totp.ticking {
		t.Error("stale tick must not stop the current loop")
	}

	// A tick for another item is ignored too.
	if _, cmd := m.handleTOTPTick(totpTickMsg{itemID: "other", gen: m.totp.gen}); cmd != nil {
		t.Error("tick for another item should be ignored")
	}
}

func TestTOTPStopsWhenLeavingScreen(t *testing.T) {
	now := time.Unix(1_700_000_010, 0)
	m, _ := totpTestModel(t, &now)
	m.screen = screenItemList
	m, cmd := m.handleTOTPTick(totpTickMsg{itemID: "fake-1", gen: m.totp.gen})
	if cmd != nil || m.totp.ticking {
		t.Error("loop should stop once the details screen is gone")
	}
}

func TestTOTPErrorWaitsForNextWindow(t *testing.T) {
	now := time.Unix(1_700_000_010, 0)
	m, fetches := totpTestModel(t, &now)
	m = m.handleTOTPLoaded(totpLoadedMsg{itemID: "fake-1", err: errors.New("fake failure")})
	if m.totp.err == "" || m.totpCode != "" {
		t.Fatalf("error not recorded: %+v code=%q", m.totp, m.totpCode)
	}
	if !strings.Contains(m.totpRow(), "fake failure") {
		t.Errorf("row = %q, want the error", m.totpRow())
	}
	tick := totpTickMsg{itemID: "fake-1", gen: m.totp.gen}
	for i := 0; i < 5; i++ {
		now = now.Add(time.Second)
		m, _ = m.handleTOTPTick(tick)
	}
	if *fetches != 1 {
		t.Errorf("fetches after error = %d, want no retry until the next window", *fetches)
	}

	// t retries straight away.
	m, _ = m.refreshTOTP(m.items[0])
	if *fetches != 2 {
		t.Errorf("fetches after t = %d, want 2", *fetches)
	}
}

func TestTOTPLoadedForOtherItemIgnored(t *testing.T) {
	now := time.Unix(1_700_000_010, 0)
	m, _ := totpTestModel(t, &now)
	m = m.handleTOTPLoaded(totpLoadedMsg{itemID: "other", code: "999999"})
	if m.totpCode == "999999" {
		t.Error("code for another item should be ignored")
	}
}

func TestTOTPResumesAfterDeletePrompt(t *testing.T) {
	now := time.Unix(1_700_000_010, 0)
	m, fetches := totpTestModel(t, &now)
	m = m.handleTOTPLoaded(totpLoadedMsg{itemID: "fake-1", code: "123456"})
	m.screen = screenItemDeleteConfirm
	m, _ = m.handleTOTPTick(totpTickMsg{itemID: "fake-1", gen: m.totp.gen}) // loop stops

	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.screen != screenItemDetail || !m.totp.ticking || cmd == nil {
		t.Fatalf("loop should restart on return: screen=%v ticking=%v", m.screen, m.totp.ticking)
	}
	if *fetches != 1 {
		t.Errorf("fetches = %d, want 1 (same window, code still valid)", *fetches)
	}
}
