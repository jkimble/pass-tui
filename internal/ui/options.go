package ui

// StartScreen selects which screen the TUI opens on (after the login check).
type StartScreen int

const (
	StartHome StartScreen = iota
	StartSearch
	StartGenerate
	StartUserInfo
)

// Option configures the initial Model state.
type Option func(*Model)

// WithStartScreen makes the TUI jump to a specific screen once logged in.
func WithStartScreen(s StartScreen) Option {
	return func(m *Model) {
		m.startScreen = s
	}
}

// NewModelWithOptions builds a Model with optional configuration.
func NewModelWithOptions(opts ...Option) Model {
	m := NewModel()
	for _, opt := range opts {
		opt(&m)
	}
	return m
}
