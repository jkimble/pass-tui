package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/atotto/clipboard"
	"github.com/jkimble/pass-tui/internal/pass"
)

func checkLoginCmd() tea.Cmd {
	return func() tea.Msg {
		return loginCheckedMsg{loggedIn: pass.IsLoggedIn()}
	}
}

func loadVaultsCmd() tea.Cmd {
	return func() tea.Msg {
		v, err := pass.FetchVaults()
		return vaultsLoadedMsg{vaults: v, err: err}
	}
}

func loadItemsCmd(v pass.Vault) tea.Cmd {
	return func() tea.Msg {
		items, err := pass.FetchItems(v.Name)
		return itemsLoadedMsg{vault: v, items: items, err: err}
	}
}

func loadAllItemsCmd() tea.Cmd {
	return func() tea.Msg {
		items, vaults, err := pass.FetchAllItems()
		return allItemsLoadedMsg{vaults: vaults, items: items, err: err}
	}
}

func loadUserInfoCmd() tea.Cmd {
	return func() tea.Msg {
		info, err := pass.FetchUserInfo()
		return userInfoLoadedMsg{info: info, err: err}
	}
}

func generateRandomCmd(o pass.GenerateRandomOpts) tea.Cmd {
	return func() tea.Msg {
		pw, err := pass.GenerateRandom(o)
		if err != nil {
			return passwordGeneratedMsg{err: err}
		}
		score, _ := pass.Score(pw)
		return passwordGeneratedMsg{password: pw, score: score}
	}
}

func generatePassphraseCmd(o pass.GeneratePassphraseOpts) tea.Cmd {
	return func() tea.Msg {
		pw, err := pass.GeneratePassphrase(o)
		if err != nil {
			return passwordGeneratedMsg{err: err}
		}
		score, _ := pass.Score(pw)
		return passwordGeneratedMsg{password: pw, score: score}
	}
}

func createLoginCmd(o pass.CreateLoginOpts) tea.Cmd {
	return func() tea.Msg {
		return itemCreatedMsg{err: pass.CreateLogin(o)}
	}
}

func updateLoginCmd(shareID, itemID string, fields map[string]string) tea.Cmd {
	return func() tea.Msg {
		return itemUpdatedMsg{err: pass.UpdateLogin(shareID, itemID, fields)}
	}
}

func trashItemCmd(it pass.Item, vaultName string) tea.Cmd {
	return func() tea.Msg {
		return itemDeletedMsg{err: pass.TrashItem(it.ShareID, it.ItemID, vaultName, it.Content.Title)}
	}
}

func logoutCmd() tea.Cmd {
	return func() tea.Msg {
		return logoutFinishedMsg{err: pass.Logout()}
	}
}

func viewItemCmd(it pass.Item, then viewAction) tea.Cmd {
	return func() tea.Msg {
		full, err := pass.ViewItem(it.ShareID, it.ItemID)
		return itemViewedMsg{item: full, then: then, err: err}
	}
}

func itemTOTPCmd(it pass.Item) tea.Cmd {
	return func() tea.Msg {
		r, err := pass.ItemTOTP(it.ShareID, it.ItemID)
		return totpLoadedMsg{itemID: it.ItemID, code: r.Code, err: err}
	}
}

func copyToClipboardCmd(label, value string) tea.Cmd {
	return func() tea.Msg {
		return clipboardCopiedMsg{label: label, err: clipboard.WriteAll(value)}
	}
}

func flashClearCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return flashClearMsg{} })
}
