package ui

import (
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/jkimble/pass-tui/internal/config"
	"github.com/jkimble/pass-tui/internal/pass"
)

type screen int

const (
	screenLoading screen = iota
	screenLoginPrompt
	screenHome
	screenVaultList
	screenItemList
	screenItemDetail
	screenItemCreate
	screenItemEdit
	screenItemDeleteConfirm
	screenSearch
	screenGenerateChoose
	screenGenerateRandom
	screenGeneratePassphrase
	screenGenerateResult
	screenUserInfo
	screenLogoutConfirm
	screenMousePrompt
	screenSettings
	screenNewItemChoose
	screenNoteCreate
	screenTrash
	screenItemFormCreate
)

// Model is the root tea.Model.
type Model struct {
	width, height int

	screen      screen
	prevScreen  screen
	startScreen StartScreen
	loadingMsg  string
	spinner     spinner.Model
	flashMsg    string
	clipHash    string // hash of a copied secret waiting to be cleared

	// Settings and mouse
	cfg            config.Config
	saveConfig     func(config.Config) error
	mouseOn        bool
	pendingLogin   *loginCheckedMsg // login check that finished during the mouse question
	promptCursor   int
	settingsCursor int
	showHelp       bool
	previewID      string // item the details pane was last asked to load
	previewErr     string
	newItemCursor  int
	noteForm       noteForm
	itemForm       itemForm
	trashItems     []pass.Item
	trashCursor    int
	trashRestored  bool // reload the item list when leaving the trash
	revealGen      int  // bumped each time the password is shown or hidden
	flashStyle     lipgloss.Style
	errMsg         string

	// Login
	loggedIn bool

	// Home
	homeCursor int

	// Vault list
	vaults       []pass.Vault
	vaultsCursor int
	currentVault pass.Vault

	// Item list
	items         []pass.Item
	itemsCursor   int
	itemFilter    textinput.Model
	itemsFiltered []int // indices into items
	filterMode    bool

	// Item detail
	revealDetail bool
	totpCode     string
	totpAt       time.Time
	totp         totpState

	// Item create / edit
	form        loginForm
	editingItem pass.Item

	// Search (global)
	searchInput   textinput.Model
	searchAll     map[string][]pass.Item
	searchVaults  []pass.Vault
	searchResults []searchHit
	searchCursor  int
	searchLoaded  bool
	searchErr     string   // set if the vault list couldn't be loaded
	searchFailed  []string // vaults whose items couldn't be loaded

	// Generate
	genChooseCursor int
	genRandom       genRandomForm
	genPassphrase   genPassphraseForm
	genPassword     string
	genScore        string

	// User info
	userInfo pass.UserInfo

	// Logout
	logoutCursor int
}

// NewModel constructs the initial root model.
func NewModel() Model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(ColorPrimary)

	filter := newTextInput()
	filter.Placeholder = "filter..."
	filter.CharLimit = 64

	search := newTextInput()
	search.Placeholder = "type to search across all vaults"
	search.CharLimit = 128

	return Model{
		screen:        screenLoading,
		loadingMsg:    "Checking Proton Pass session...",
		spinner:       sp,
		itemFilter:    filter,
		searchInput:   search,
		genRandom:     newGenRandomForm(config.DefaultPasswordLength),
		genPassphrase: newGenPassphraseForm(),
		flashStyle:    SuccessStyle,
	}
}

func (m Model) Init() tea.Cmd {
	// Ask the terminal for its background colour, to pick light or dark colours.
	return tea.Batch(m.spinner.Tick, checkLoginCmd(), tea.RequestBackgroundColor)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	// Load details for the side pane when the selected item changes.
	if nm, ok := next.(Model); ok {
		nm, preview := nm.schedulePreview()
		return nm, tea.Batch(cmd, preview)
	}
	return next, cmd
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case flashClearMsg:
		m.flashMsg = ""
		return m, nil

	case clipboardCopiedMsg:
		if msg.err != nil {
			m.flashStyle = ErrorStyle
			m.flashMsg = "Copy failed: " + msg.err.Error()
		} else if msg.secretHash != "" {
			return m.onSecretCopied(msg)
		} else {
			m.flashStyle = SuccessStyle
			m.flashMsg = msg.label + " copied to clipboard"
		}
		return m, flashClearCmd(2 * time.Second)

	case clipboardClearMsg:
		return m.onClipboardClear(msg)

	case revealHideMsg:
		return m.onRevealHide(msg), nil

	case loginCheckedMsg:
		if m.screen == screenMousePrompt {
			// Finish the question first; this is handled once it's answered.
			m.pendingLogin = &msg
			return m, nil
		}
		m.loggedIn = msg.loggedIn
		if !m.loggedIn {
			m.screen = screenLoginPrompt
			return m, nil
		}
		return m.enterStartScreen()

	case loginFinishedMsg:
		if msg.err != nil {
			m.errMsg = "Login failed: " + msg.err.Error()
			m.screen = screenLoginPrompt
			return m, nil
		}
		m.screen = screenLoading
		m.loadingMsg = "Verifying session..."
		return m, checkLoginCmd()

	case logoutFinishedMsg:
		if msg.err != nil {
			m.errMsg = "Logout failed: " + msg.err.Error()
		} else {
			m.flashMsg = "Logged out"
			m.flashStyle = SuccessStyle
			m.loggedIn = false
		}
		m.screen = screenLoginPrompt
		return m, flashClearCmd(2 * time.Second)

	case vaultsLoadedMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
		} else {
			m.setVaults(msg.vaults)
			m.errMsg = ""
		}
		// A background refresh can finish after you've moved on, so only
		// switch screens if this load was the one being waited on.
		if m.screen == screenLoading {
			m.screen = screenVaultList
		}
		return m, nil

	case itemsLoadedMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
		} else {
			// Keep the same item selected when reloading the same vault,
			// for example after an edit.
			prevID := ""
			if m.currentVault.Name == msg.vault.Name {
				if it, ok := m.selectedItemOnList(); ok {
					prevID = it.ItemID
				}
			}
			m.items = msg.items
			m.currentVault = msg.vault
			m.errMsg = ""
			m.itemsCursor = 0
			m.applyItemFilter()
			if prevID != "" {
				m.selectItem(prevID)
			}
		}
		m.screen = screenItemList
		return m, nil

	case allItemsLoadedMsg:
		m.searchLoaded = true
		m.searchErr = ""
		if msg.err != nil {
			m.searchErr = msg.err.Error()
			return m, nil
		}
		m.searchAll = msg.all.Items
		m.searchVaults = msg.all.Vaults
		m.searchFailed = msg.all.Failed
		m.setVaults(msg.all.Vaults)
		m.refreshSearch()
		return m, nil

	case userInfoLoadedMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
		} else {
			m.userInfo = msg.info
		}
		m.screen = screenUserInfo
		return m, nil

	case passwordGeneratedMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			m.screen = screenGenerateChoose
			return m, nil
		}
		m.genPassword = msg.password
		m.genScore = msg.score
		m.screen = screenGenerateResult
		return m, nil

	case itemCreatedMsg:
		if msg.err != nil {
			m.errMsg = "Create failed: " + msg.err.Error()
			return m, nil
		}
		m.flashMsg = "Item created"
		m.searchLoaded = false // search reloads next time it opens
		m.flashStyle = SuccessStyle
		m.screen = screenLoading
		m.loadingMsg = "Refreshing items..."
		return m, tea.Batch(flashClearCmd(2*time.Second), loadItemsCmd(m.currentVault))

	case itemUpdatedMsg:
		if msg.err != nil {
			m.errMsg = "Update failed: " + msg.err.Error()
			return m, nil
		}
		m.flashMsg = "Item updated"
		m.searchLoaded = false // search reloads next time it opens
		m.flashStyle = SuccessStyle
		m.screen = screenLoading
		m.loadingMsg = "Refreshing items..."
		return m, tea.Batch(flashClearCmd(2*time.Second), loadItemsCmd(m.currentVault))

	case itemDeletedMsg:
		if msg.err != nil {
			m.errMsg = "Delete failed: " + msg.err.Error()
			m.screen = screenItemList
			return m, nil
		}
		m.flashMsg = "Item moved to trash"
		m.searchLoaded = false // search reloads next time it opens
		m.flashStyle = SuccessStyle
		m.screen = screenLoading
		m.loadingMsg = "Refreshing items..."
		return m, tea.Batch(flashClearCmd(2*time.Second), loadItemsCmd(m.currentVault))

	case itemViewedMsg:
		if msg.err != nil && msg.then == viewPreview {
			m.previewErr = msg.err.Error()
			return m, nil
		}
		if msg.err != nil {
			m.errMsg = "Couldn't load item: " + msg.err.Error()
			if m.screen == screenLoading {
				m.screen = screenItemList
			}
			return m, nil
		}
		it := msg.item
		// Cache the details on the list entry, keeping list-only fields like Type.
		for i := range m.items {
			if m.items[i].ItemID == it.ItemID {
				m.items[i].Content = it.Content
				m.items[i].Loaded = true
				it = m.items[i]
				break
			}
		}
		return m.afterView(it, msg.then)

	case totpLoadedMsg:
		return m.handleTOTPLoaded(msg), nil

	case previewMsg:
		return m.loadPreview(msg)

	case trashLoadedMsg:
		return m.onTrashLoaded(msg)

	case itemRestoredMsg:
		return m.onItemRestored(msg)

	case urlOpenedMsg:
		if msg.err != nil {
			m.flashMsg = ""
			m.errMsg = "Couldn't open the URL: " + msg.err.Error()
		}
		return m, nil

	case totpTickMsg:
		return m.handleTOTPTick(msg)

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.BackgroundColorMsg:
		applyTheme(msg.IsDark())
		m.restyleInputs()
		return m, nil

	case tea.PasteMsg:
		return m.paste(msg)

	case tea.KeyPressMsg:
		// Global shortcuts.
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}
		next, cmd := m.handleKey(msg)
		if nm, ok := next.(Model); ok {
			nm, resume := nm.resumeTOTP()
			return nm, tea.Batch(cmd, resume)
		}
		return next, cmd
	}

	return m, nil
}

// paste puts pasted text into the text box being typed in. Pastes anywhere
// else are ignored, so pasted letters can't trigger shortcuts.
func (m Model) paste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch {
	case m.screen == screenItemList && m.filterMode:
		m.itemFilter, cmd = m.itemFilter.Update(msg)
		m.applyItemFilter()
	case m.screen == screenSearch:
		m.searchInput, cmd = m.searchInput.Update(msg)
		m.refreshSearch()
	case (m.screen == screenItemCreate || m.screen == screenItemEdit) && m.form.cursor < len(m.form.fields):
		m.form.fields[m.form.cursor], cmd = m.form.fields[m.form.cursor].Update(msg)
	case m.screen == screenNoteCreate:
		return m.pasteIntoNote(msg)
	case m.screen == screenItemFormCreate:
		return m.pasteIntoItemForm(msg)
	}
	return m, cmd
}

// View draws the screen. Terminal modes are part of the view in Bubble Tea
// v2: the alternate screen is always on, and mouse reporting follows the
// mouse setting.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	if m.mouseOn {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

// render draws the screen's content.
func (m Model) render() string {
	header := Header("Pass TUI")
	crumbs := m.breadcrumbs()
	var body string
	switch m.screen {
	case screenLoading:
		body = m.viewLoading()
	case screenLoginPrompt:
		body = m.viewLoginPrompt()
	case screenHome:
		body = m.viewHome()
	case screenVaultList:
		body = m.viewVaultList()
	case screenItemList:
		body = m.viewItemList()
	case screenItemDetail:
		body = m.viewItemDetail()
	case screenItemCreate, screenItemEdit:
		body = m.viewLoginForm()
	case screenItemDeleteConfirm:
		body = m.viewItemDeleteConfirm()
	case screenSearch:
		body = m.viewSearch()
	case screenGenerateChoose:
		body = m.viewGenerateChoose()
	case screenGenerateRandom:
		body = m.viewGenerateRandomForm()
	case screenGeneratePassphrase:
		body = m.viewGeneratePassphraseForm()
	case screenGenerateResult:
		body = m.viewGenerateResult()
	case screenUserInfo:
		body = m.viewUserInfo()
	case screenLogoutConfirm:
		body = m.viewLogoutConfirm()
	case screenMousePrompt:
		body = m.viewMousePrompt()
	case screenSettings:
		body = m.viewSettings()
	case screenNewItemChoose:
		body = m.viewNewItemChoose()
	case screenNoteCreate:
		body = m.viewNoteForm()
	case screenTrash:
		body = m.viewTrash()
	case screenItemFormCreate:
		body = m.viewItemForm()
	default:
		body = "Unknown screen"
	}
	if m.showHelp {
		body = m.viewHelp()
	}

	parts := []string{header}
	if crumbs != "" {
		parts = append(parts, crumbs)
	}
	parts = append(parts, body)
	if m.errMsg != "" {
		parts = append(parts, ErrorStyle.Render("✖ "+m.errMsg))
	}
	if m.flashMsg != "" {
		parts = append(parts, m.flashStyle.Render(m.flashMsg))
	}
	// Scan records where each clickable row ended up and strips its markers.
	return zone.Scan(lipgloss.JoinVertical(lipgloss.Left, parts...) + "\n")
}

// enterStartScreen routes to the configured initial screen after a successful login check.
func (m Model) enterStartScreen() (tea.Model, tea.Cmd) {
	target := m.startScreen
	// Only honor the override once, on the very first login check.
	m.startScreen = StartHome
	switch target {
	case StartSearch:
		m.screen = screenSearch
		m.searchInput.Focus()
		return m, loadAllItemsCmd()
	case StartGenerate:
		m.screen = screenGenerateChoose
		return m, nil
	case StartUserInfo:
		m.screen = screenLoading
		m.loadingMsg = "Loading user info..."
		return m, loadUserInfoCmd()
	default:
		m.screen = screenHome
		return m, nil
	}
}

func (m Model) breadcrumbs() string {
	switch m.screen {
	case screenHome:
		return Crumb("Home")
	case screenVaultList:
		return Crumb("Home", "Vaults")
	case screenItemList:
		return Crumb("Home", "Vaults", m.currentVault.Name)
	case screenItemDetail:
		title := "(item)"
		if it, ok := m.selectedItem(); ok {
			title = it.Content.Title
		}
		return Crumb("Home", "Vaults", m.currentVault.Name, title)
	case screenItemCreate:
		return Crumb("Home", "Vaults", m.currentVault.Name, "New Login")
	case screenItemEdit:
		return Crumb("Home", "Vaults", m.currentVault.Name, m.editingItem.Content.Title, "Edit")
	case screenItemDeleteConfirm:
		return Crumb("Home", "Vaults", m.currentVault.Name, m.editingItem.Content.Title, "Delete?")
	case screenSearch:
		return Crumb("Home", "Search")
	case screenGenerateChoose, screenGenerateRandom, screenGeneratePassphrase, screenGenerateResult:
		return Crumb("Home", "Generate Password")
	case screenUserInfo:
		return Crumb("Home", "User Info")
	case screenLogoutConfirm:
		return Crumb("Home", "Logout")
	case screenSettings:
		return Crumb("Home", "Settings")
	case screenNewItemChoose:
		return Crumb("Home", "Vaults", m.currentVault.Name, "New")
	case screenNoteCreate:
		return Crumb("Home", "Vaults", m.currentVault.Name, "New Note")
	case screenTrash:
		return Crumb("Home", "Vaults", m.currentVault.Name, "Trash")
	case screenItemFormCreate:
		return Crumb("Home", "Vaults", m.currentVault.Name, "New "+m.itemForm.kind.name)
	}
	return ""
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	next, cmd := m.routeKey(msg)
	// A revealed password is hidden again as soon as you leave its screen.
	if nm, ok := next.(Model); ok && nm.screen != screenItemDetail {
		nm.revealDetail = false
		next = nm
	}
	return next, cmd
}

func (m Model) routeKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	// Clear inline error on any key.
	m.errMsg = ""

	// Any key closes the help screen; ? opens it where it isn't typed text.
	if m.showHelp {
		m.showHelp = false
		return m, nil
	}
	if msg.String() == "?" && m.helpAvailable() {
		m.showHelp = true
		return m, nil
	}

	switch m.screen {
	case screenLoginPrompt:
		return m.keyLoginPrompt(msg)
	case screenHome:
		return m.keyHome(msg)
	case screenVaultList:
		return m.keyVaultList(msg)
	case screenItemList:
		return m.keyItemList(msg)
	case screenItemDetail:
		return m.keyItemDetail(msg)
	case screenItemCreate:
		return m.keyLoginForm(msg, false)
	case screenItemEdit:
		return m.keyLoginForm(msg, true)
	case screenItemDeleteConfirm:
		return m.keyItemDeleteConfirm(msg)
	case screenSearch:
		return m.keySearch(msg)
	case screenGenerateChoose:
		return m.keyGenerateChoose(msg)
	case screenGenerateRandom:
		return m.keyGenerateRandomForm(msg)
	case screenGeneratePassphrase:
		return m.keyGeneratePassphraseForm(msg)
	case screenGenerateResult:
		return m.keyGenerateResult(msg)
	case screenUserInfo:
		return m.keyUserInfo(msg)
	case screenLogoutConfirm:
		return m.keyLogoutConfirm(msg)
	case screenMousePrompt:
		return m.keyMousePrompt(msg)
	case screenSettings:
		return m.keySettings(msg)
	case screenNewItemChoose:
		return m.keyNewItemChoose(msg)
	case screenNoteCreate:
		return m.keyNoteForm(msg)
	case screenTrash:
		return m.keyTrash(msg)
	case screenItemFormCreate:
		return m.keyItemForm(msg)
	}
	return m, nil
}
