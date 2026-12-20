package ui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestTruncate(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want string
	}{
		{"Social", 20, "Social"},
		{"twitter.com", 6, "twitt…"},
		{"日本語のタイトル", 7, "日本語…"},
		{"", 5, ""},
		{"abc", 0, ""},
	}
	for _, c := range cases {
		got := truncate(c.in, c.n)
		if got != c.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
		}
		if lipgloss.Width(got) > c.n {
			t.Errorf("truncate(%q, %d) is %d columns wide", c.in, c.n, lipgloss.Width(got))
		}
	}
}

func TestPad(t *testing.T) {
	for _, s := range []string{"Social", "日本語", ""} {
		if w := lipgloss.Width(pad(s, 10)); w != 10 {
			t.Errorf("pad(%q, 10) is %d columns, want 10", s, w)
		}
	}
	if got := pad("longer than ten", 10); got != "longer than ten" {
		t.Errorf("pad shouldn't cut long strings, got %q", got)
	}
}
