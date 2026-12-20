package ui

import "github.com/jkimble/pass-tui/internal/pass"

// Async message types delivered as tea.Cmd results.

type loginCheckedMsg struct {
	loggedIn bool
}

type loginFinishedMsg struct {
	err error
}

type logoutFinishedMsg struct {
	err error
}

type vaultsLoadedMsg struct {
	vaults []pass.Vault
	err    error
}

type itemsLoadedMsg struct {
	vault pass.Vault
	items []pass.Item
	err   error
}

type allItemsLoadedMsg struct {
	all pass.AllItems
	err error
}

type userInfoLoadedMsg struct {
	info pass.UserInfo
	err  error
}

type passwordGeneratedMsg struct {
	password string
	score    string
	err      error
}

type itemCreatedMsg struct {
	err error
}

type itemUpdatedMsg struct {
	err error
}

type itemDeletedMsg struct {
	err error
}

type totpLoadedMsg struct {
	itemID string
	code   string
	err    error
}

// viewAction is what to do once an item's details have loaded.
type viewAction int

const (
	viewDetail viewAction = iota
	viewEdit
	viewCopyPassword
	viewCopyUser
	viewPreview // just load it, for the details pane
	viewOpenURL
)

type itemViewedMsg struct {
	item pass.Item
	then viewAction
	err  error
}

type clipboardCopiedMsg struct {
	label      string
	err        error
	secretHash string // set for passwords and TOTP codes, which get cleared
}

type flashClearMsg struct{}
