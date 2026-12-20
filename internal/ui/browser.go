package ui

import (
	"errors"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jkimble/pass-tui/internal/pass"
)

// urlOpenedMsg reports whether the browser could be started.
type urlOpenedMsg struct {
	err error
}

// startBrowser hands a URL to the system's opener: `open` on macOS,
// `xdg-open` elsewhere. It runs the program directly, never through a shell.
// It's a variable so tests never open a real browser.
var startBrowser = func(u string) error {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	return exec.Command(name, u).Start()
}

// webURL checks that s is a web address and returns it ready to open.
// A bare domain like "example.com" gets https:// added. Anything else, such as
// file: or javascript: links, is refused, since stored URLs may come from
// anywhere.
func webURL(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("this item has no URL")
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", errors.New("this item's URL isn't a web address")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("only http and https URLs can be opened")
	}
	return u.String(), nil
}

// openURLCmd opens the first URL of a login in the browser.
func openURLCmd(raw string) tea.Cmd {
	return func() tea.Msg {
		u, err := webURL(raw)
		if err != nil {
			return urlOpenedMsg{err: err}
		}
		return urlOpenedMsg{err: startBrowser(u)}
	}
}

// openItemURL opens the item's first URL. Lists only know titles, so the
// details are fetched first if needed (see afterView).
func (m Model) openItemURL(it pass.Item) (tea.Model, tea.Cmd) {
	l := it.Content.Content.Login
	if l == nil || len(l.URLs) == 0 {
		m.errMsg = "This item has no URL"
		return m, nil
	}
	m.flashStyle = SuccessStyle
	m.flashMsg = "Opening " + truncate(l.URLs[0], 50)
	return m, tea.Batch(openURLCmd(l.URLs[0]), flashClearCmd(2*time.Second))
}
