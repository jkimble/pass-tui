package ui

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jkimble/pass-tui/internal/pass"
)

// Live TOTP codes on the item details screen.
//
// pass-cli produces every code. The TotpURI is read only for its period, so
// the countdown and the refresh at each new window line up with the code.

const (
	defaultTOTPPeriod = 30
	totpBarWidth      = 10
	totpWarnSeconds   = 5
)

// Swapped out in tests.
var (
	totpNow      = time.Now
	totpFetchCmd = itemTOTPCmd
)

// totpState tracks the ticking loop for the item on the details screen.
type totpState struct {
	itemID  string
	gen     int    // bumped each time a loop starts; older ticks are dropped
	ticking bool   // a tick for gen is scheduled
	period  int64  // seconds per code
	window  int64  // window a fetch was last started for
	err     string // last fetch error, shown on the TOTP row
}

// totpTickMsg fires once a second while the details screen shows itemID.
type totpTickMsg struct {
	itemID string
	gen    int
}

// totpPeriod returns the period from an otpauth URI, or 30 if it's missing
// or invalid.
func totpPeriod(uri string) int64 {
	u, err := url.Parse(strings.TrimSpace(uri))
	if err != nil {
		return defaultTOTPPeriod
	}
	p, err := strconv.ParseInt(u.Query().Get("period"), 10, 64)
	if err != nil || p <= 0 || p > 24*60*60 {
		return defaultTOTPPeriod
	}
	return p
}

// totpWindow is the index of the code window that now falls in.
func totpWindow(now time.Time, period int64) int64 {
	return now.Unix() / period
}

// totpSecondsLeft is how long the current code has left.
func totpSecondsLeft(now time.Time, period int64) int64 {
	return period - now.Unix()%period
}

func totpTick(itemID string, gen int) tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return totpTickMsg{itemID: itemID, gen: gen}
	})
}

// startTOTP starts a ticking loop for it, fetching a code unless one was
// already fetched for the current window. fresh forgets any earlier code.
func (m Model) startTOTP(it pass.Item, fresh bool) (Model, tea.Cmd) {
	l := it.Content.Content.Login
	if l == nil || l.TotpURI == "" {
		m.totp = totpState{gen: m.totp.gen + 1}
		return m, nil
	}
	if fresh || m.totp.itemID != it.ItemID {
		m.totp = totpState{itemID: it.ItemID, gen: m.totp.gen, window: -1}
	}
	m.totp.period = totpPeriod(l.TotpURI)
	m.totp.gen++
	m.totp.ticking = true
	cmds := []tea.Cmd{totpTick(it.ItemID, m.totp.gen)}
	if w := totpWindow(totpNow(), m.totp.period); w != m.totp.window {
		m.totp.window = w
		cmds = append(cmds, totpFetchCmd(it))
	}
	return m, tea.Batch(cmds...)
}

// resumeTOTP restarts the loop after returning to the details screen
// (e.g. from the delete prompt) if it isn't already running.
func (m Model) resumeTOTP() (Model, tea.Cmd) {
	if m.screen != screenItemDetail {
		return m, nil
	}
	it, ok := m.selectedItem()
	if !ok || (m.totp.ticking && m.totp.itemID == it.ItemID) {
		return m, nil
	}
	return m.startTOTP(it, false)
}

// refreshTOTP fetches a new code now (the t key).
func (m Model) refreshTOTP(it pass.Item) (Model, tea.Cmd) {
	if !m.totp.ticking || m.totp.itemID != it.ItemID {
		m.totp.window = -1 // make sure startTOTP fetches
		return m.startTOTP(it, false)
	}
	m.totp.window = totpWindow(totpNow(), m.totp.period)
	return m, totpFetchCmd(it)
}

// handleTOTPTick fetches a new code when the window rolls over and schedules
// the next tick. Ticks from an older loop, or after leaving the screen, stop.
func (m Model) handleTOTPTick(msg totpTickMsg) (Model, tea.Cmd) {
	if msg.gen != m.totp.gen || msg.itemID != m.totp.itemID {
		return m, nil
	}
	it, ok := m.selectedItem()
	if m.screen != screenItemDetail || !ok || it.ItemID != msg.itemID {
		m.totp.ticking = false
		return m, nil
	}
	next := totpTick(msg.itemID, msg.gen)
	if w := totpWindow(totpNow(), m.totp.period); w != m.totp.window {
		m.totp.window = w
		return m, tea.Batch(next, totpFetchCmd(it))
	}
	return m, next
}

// handleTOTPLoaded stores a fetched code, or the error, for the shown item.
func (m Model) handleTOTPLoaded(msg totpLoadedMsg) Model {
	if msg.itemID != m.totp.itemID {
		return m
	}
	if msg.err != nil {
		m.totp.err = msg.err.Error()
		m.totpCode = ""
		return m
	}
	m.totp.err = ""
	m.totpCode = msg.code
	m.totpAt = totpNow()
	return m
}

// totpRow renders the value of the TOTP row on the details screen.
func (m Model) totpRow() string {
	if m.totp.err != "" {
		return ErrorStyle.Render("error: "+m.totp.err) + DimStyle.Render("  (t to retry)")
	}
	if m.totpCode == "" {
		return DimStyle.Render("fetching...")
	}
	period := m.totp.period
	if period <= 0 {
		period = defaultTOTPPeriod
	}
	return StrongStyle.Render(formatTOTPCode(m.totpCode)) + "  " + totpCountdown(totpSecondsLeft(totpNow(), period), period)
}

// formatTOTPCode splits a 6-digit code as "123 456" for reading. Display only.
func formatTOTPCode(code string) string {
	if len(code) == 6 {
		return code[:3] + " " + code[3:]
	}
	return code
}

// totpCountdown renders e.g. "▓▓▓▓░░░░░░ 12s", in the warning colour near
// the end of the window.
func totpCountdown(left, period int64) string {
	filled := int((left*totpBarWidth + period - 1) / period)
	if filled > totpBarWidth {
		filled = totpBarWidth
	}
	if filled < 0 {
		filled = 0
	}
	s := strings.Repeat("▓", filled) + strings.Repeat("░", totpBarWidth-filled) + fmt.Sprintf(" %ds", left)
	if left <= totpWarnSeconds {
		return WarnStyle.Render(s)
	}
	return DimStyle.Render(s)
}
