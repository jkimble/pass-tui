package ui

// Text helpers shared by every screen.

import (
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
)

// visibleWindow returns the range of rows [start, end) to draw so the cursor
// row stays on screen. reserved is how many screen lines the rest of the
// view (header, help text and so on) takes up.
func (m Model) visibleWindow(cursor, total, reserved int) (int, int) {
	rows := 15
	if m.height > 0 {
		rows = m.height - reserved
	}
	if rows < 3 {
		rows = 3
	}
	start := 0
	if cursor >= rows {
		start = cursor - rows + 1
	}
	end := start + rows
	if end > total {
		end = total
	}
	return start, end
}

// formatTime shows a pass-cli timestamp as a short date. Its exact format
// isn't known yet, so anything that doesn't parse is shown as-is.
func formatTime(s string) string {
	if s == "" {
		return "—"
	}
	if t, ok := parseTime(s); ok {
		return t.Local().Format("Jan 2, 2006")
	}
	return truncate(s, 20)
}

// parseTime reads a pass-cli timestamp. The exact format isn't documented,
// so it accepts Unix timestamps (seconds or milliseconds) and the common
// date layouts. Zero or negative timestamps mean "never".
func parseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		switch {
		case n <= 0:
			return time.Time{}, false
		case n > 1e12: // milliseconds
			return time.UnixMilli(n), true
		default:
			return time.Unix(n, 0), true
		}
	}
	for _, layout := range []string{
		time.RFC3339Nano, time.RFC3339,
		"2006-01-02T15:04:05.999999999", "2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999999 -0700 MST", "2006-01-02 15:04:05 -0700 MST",
		"2006-01-02 15:04:05.999999999 MST", "2006-01-02 15:04:05 MST",
		"2006-01-02 15:04:05.999999999", "2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			if t.Year() <= 1970 {
				return time.Time{}, false
			}
			return t, true
		}
	}
	return time.Time{}, false
}

// truncate shortens s to at most n terminal columns, ending in "…" if cut.
// It counts display width, so emoji and non-English titles aren't split.
func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= n {
		return s
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if w+rw > n-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	return b.String() + "…"
}

// pad right-pads s with spaces to n terminal columns.
func pad(s string, n int) string {
	if w := lipgloss.Width(s); w < n {
		return s + strings.Repeat(" ", n-w)
	}
	return s
}
