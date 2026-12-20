package ui

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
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

type searchHit struct {
	VaultName string
	Item      pass.Item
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

// ----- Key routing -----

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

// ----- Loading -----

func (m Model) viewLoading() string {
	return "\n  " + m.spinner.View() + " " + m.loadingMsg + "\n"
}

// ----- Login prompt -----

var loginPromptOptions = []string{"Log In", "Exit"}

func (m Model) viewLoginPrompt() string {
	var b strings.Builder
	b.WriteString(WarnStyle.Render("⚠ You are not logged in to Proton Pass CLI.") + "\n\n")
	for i, opt := range loginPromptOptions {
		b.WriteString(m.menuLine(screenLoginPrompt, i, opt, i == m.homeCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ select • enter confirm • q quit"))
	return b.String()
}

func (m Model) keyLoginPrompt(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.homeCursor > 0 {
			m.homeCursor--
		}
	case "down", "j":
		if m.homeCursor < len(loginPromptOptions)-1 {
			m.homeCursor++
		}
	case "q", "esc":
		return m, tea.Quit
	case "enter":
		switch loginPromptOptions[m.homeCursor] {
		case "Log In":
			return m, tea.ExecProcess(execLogin(), func(err error) tea.Msg {
				return loginFinishedMsg{err: err}
			})
		case "Exit":
			return m, tea.Quit
		}
	}
	return m, nil
}

// ----- Home -----

var homeOptions = []struct {
	label  string
	screen screen
	setup  func(Model) (Model, tea.Cmd)
}{
	{label: "List Vaults", screen: screenLoading, setup: func(m Model) (Model, tea.Cmd) {
		if len(m.vaults) > 0 {
			// Show the vaults we already have right away, and refresh them
			// in the background.
			m.screen = screenVaultList
			return m, loadVaultsCmd()
		}
		m.screen = screenLoading
		m.loadingMsg = "Loading vaults..."
		return m, loadVaultsCmd()
	}},
	{label: "Search", screen: screenSearch, setup: func(m Model) (Model, tea.Cmd) {
		m.screen = screenSearch
		m.searchInput.Focus()
		var cmds []tea.Cmd
		if !m.searchLoaded {
			m.loadingMsg = "Loading items..."
			cmds = append(cmds, loadAllItemsCmd())
		}
		return m, tea.Batch(cmds...)
	}},
	{label: "Generate Password", screen: screenGenerateChoose, setup: func(m Model) (Model, tea.Cmd) {
		m.screen = screenGenerateChoose
		m.genChooseCursor = 0
		return m, nil
	}},
	{label: "Show User Info", screen: screenLoading, setup: func(m Model) (Model, tea.Cmd) {
		m.screen = screenLoading
		m.loadingMsg = "Loading user info..."
		return m, loadUserInfoCmd()
	}},
	{label: "Settings", screen: screenSettings, setup: func(m Model) (Model, tea.Cmd) {
		m.screen = screenSettings
		m.settingsCursor = 0
		return m, nil
	}},
	{label: "Log Out", screen: screenLogoutConfirm, setup: func(m Model) (Model, tea.Cmd) {
		m.screen = screenLogoutConfirm
		m.logoutCursor = 1
		return m, nil
	}},
	{label: "Exit", screen: screenHome, setup: func(m Model) (Model, tea.Cmd) {
		return m, tea.Quit
	}},
}

func (m Model) viewHome() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("What would you like to do?") + "\n\n")
	for i, opt := range homeOptions {
		b.WriteString(m.menuLine(screenHome, i, opt.label, i == m.homeCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ navigate • enter select • q quit • ? help"))
	return b.String()
}

func (m Model) keyHome(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.homeCursor > 0 {
			m.homeCursor--
		}
	case "down", "j":
		if m.homeCursor < len(homeOptions)-1 {
			m.homeCursor++
		}
	case "q":
		return m, tea.Quit
	case "enter":
		opt := homeOptions[m.homeCursor]
		return opt.setup(m)
	}
	return m, nil
}

// ----- Vault list -----

func (m Model) viewVaultList() string {
	if len(m.vaults) == 0 {
		return DimStyle.Render("No vaults found.") + "\n" + HelpStyle.Render("esc back to home")
	}
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Select a vault") + "\n\n")
	for i, v := range m.vaults {
		line := v.Name
		if v.Count > 0 {
			line += DimStyle.Render(fmt.Sprintf("  (%d)", v.Count))
		}
		b.WriteString(m.menuLine(screenVaultList, i, line, i == m.vaultsCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ • enter open • esc home • ? help"))
	return b.String()
}

func (m Model) keyVaultList(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.vaultsCursor > 0 {
			m.vaultsCursor--
		}
	case "down", "j":
		if m.vaultsCursor < len(m.vaults)-1 {
			m.vaultsCursor++
		}
	case "esc", "q":
		m.screen = screenHome
	case "enter":
		if len(m.vaults) == 0 {
			return m, nil
		}
		v := m.vaults[m.vaultsCursor]
		m.currentVault = v
		m.screen = screenLoading
		m.loadingMsg = "Loading items from " + v.Name + "..."
		return m, loadItemsCmd(v)
	}
	return m, nil
}

// ----- Item list -----

func (m *Model) applyItemFilter() {
	q := strings.ToLower(strings.TrimSpace(m.itemFilter.Value()))
	m.itemsFiltered = m.itemsFiltered[:0]
	for i, it := range m.items {
		if q == "" || itemMatches(it, q) {
			m.itemsFiltered = append(m.itemsFiltered, i)
		}
	}
	sortItems(m.items, m.itemsFiltered, m.cfg.SortOrder())
	if m.itemsCursor >= len(m.itemsFiltered) {
		m.itemsCursor = 0
	}
}

// sortItems orders idx, a list of positions in items, by name or by last use.
// Ties, and items never used, fall back to name order.
func sortItems(items []pass.Item, idx []int, order string) {
	byName := func(a, b pass.Item) int {
		return strings.Compare(strings.ToLower(a.Content.Title), strings.ToLower(b.Content.Title))
	}
	slices.SortStableFunc(idx, func(i, j int) int {
		a, b := items[i], items[j]
		if order == config.SortRecent {
			ta, okA := parseTime(a.LastUseTime)
			tb, okB := parseTime(b.LastUseTime)
			switch {
			case okA && okB && !ta.Equal(tb):
				return tb.Compare(ta) // newest first
			case okA && !okB:
				return -1
			case okB && !okA:
				return 1
			}
		}
		return byName(a, b)
	})
}

// cycleSort switches the item list between name and last-used order, keeping
// the same item selected, and saves the choice.
func (m Model) cycleSort() (tea.Model, tea.Cmd) {
	prev, hadPrev := m.selectedItemOnList()
	if m.cfg.SortOrder() == config.SortName {
		m.cfg.Sort = config.SortRecent
	} else {
		m.cfg.Sort = config.SortName
	}
	m.applyItemFilter()
	if hadPrev {
		m.selectItem(prev.ItemID)
	}
	m.saveSettings()
	m.flashStyle = SuccessStyle
	m.flashMsg = "Sorted by " + sortLabel(m.cfg.SortOrder())
	return m, flashClearCmd(2 * time.Second)
}

func sortLabel(order string) string {
	if order == config.SortRecent {
		return "last used"
	}
	return "name"
}

func itemMatches(it pass.Item, q string) bool {
	t := strings.ToLower(it.Content.Title)
	if strings.Contains(t, q) {
		return true
	}
	if l := it.Content.Content.Login; l != nil {
		if strings.Contains(strings.ToLower(l.Username), q) ||
			strings.Contains(strings.ToLower(l.Email), q) ||
			strings.Contains(strings.ToLower(strings.Join(l.URLs, " ")), q) {
			return true
		}
	}
	if strings.Contains(strings.ToLower(it.Content.Note), q) {
		return true
	}
	return false
}

func (m Model) viewItemList() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render(m.currentVault.Name) + "\n")

	// Filter line.
	if m.filterMode || m.itemFilter.Value() != "" {
		b.WriteString(LabelStyle.Render("filter: ") + m.itemFilter.View() + "\n")
	}

	if len(m.items) == 0 {
		b.WriteString("\n" + WarnStyle.Render("⚠ This vault is empty.") + "\n")
		b.WriteString(HelpStyle.Render("n new • t trash • esc back"))
		return b.String()
	}

	// Column widths. On wide terminals the list shares the screen with a
	// details pane, so the "Last used" column is dropped.
	twoPane := m.twoPane()
	titleW := 36
	listW := 0
	if twoPane {
		listW = m.width * 11 / 20
		titleW = listW - 2 - 2 - 12 - 3
	} else if m.width > 100 {
		titleW = m.width / 2
	}

	var list strings.Builder
	header := "  " + pad("Title", titleW) + "  " + pad("Type", 12)
	if !twoPane {
		header += "  Last used"
	}
	list.WriteString(DimStyle.Render(" "+header) + "\n")

	start, end := m.visibleWindow(m.itemsCursor, len(m.itemsFiltered), m.itemListReserved())
	for visIdx := start; visIdx < end; visIdx++ {
		it := m.items[m.itemsFiltered[visIdx]]
		row := pad(truncate(it.Content.Title, titleW), titleW) + "  " + pad(truncate(it.Type, 12), 12)
		if !twoPane {
			row += "  " + formatTime(it.LastUseTime)
		}
		list.WriteString(m.menuLine(screenItemList, visIdx, row, visIdx == m.itemsCursor))
	}
	if twoPane {
		paneW := m.width - listW - 2
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(listW).Render(list.String()), "  ", m.previewPane(paneW)) + "\n")
	} else {
		b.WriteString(list.String())
	}

	help := "enter open • / filter • s sort • c/u copy • o url • n new • e edit • d delete • t trash • ? help"
	b.WriteString(HelpStyle.Render(help))
	return b.String()
}

func (m Model) selectedItem() (pass.Item, bool) {
	if m.screen == screenItemDetail || m.screen == screenItemList || m.screen == screenItemDeleteConfirm || m.screen == screenItemEdit {
		if len(m.itemsFiltered) == 0 || m.itemsCursor >= len(m.itemsFiltered) {
			return pass.Item{}, false
		}
		idx := m.itemsFiltered[m.itemsCursor]
		if idx >= len(m.items) {
			return pass.Item{}, false
		}
		return m.items[idx], true
	}
	return pass.Item{}, false
}

func (m Model) keyItemList(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	// Filter input mode.
	if m.filterMode {
		switch msg.String() {
		case "esc":
			m.filterMode = false
			m.itemFilter.Blur()
			m.itemFilter.SetValue("")
			m.applyItemFilter()
			return m, nil
		case "enter":
			m.filterMode = false
			m.itemFilter.Blur()
			return m, nil
		}
		var cmd tea.Cmd
		m.itemFilter, cmd = m.itemFilter.Update(msg)
		m.applyItemFilter()
		return m, cmd
	}

	switch msg.String() {
	case "up", "k":
		if m.itemsCursor > 0 {
			m.itemsCursor--
		}
	case "down", "j":
		if m.itemsCursor < len(m.itemsFiltered)-1 {
			m.itemsCursor++
		}
	case "/":
		m.filterMode = true
		m.itemFilter.Focus()
		return m, textinput.Blink
	case "n":
		m.newItemCursor = 0
		m.screen = screenNewItemChoose
	case "t":
		return m.openTrash()
	case "e":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewEdit)
		}
	case "d":
		if it, ok := m.selectedItem(); ok {
			m.editingItem = it
			m.screen = screenItemDeleteConfirm
		}
	case "c":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewCopyPassword)
		}
	case "u":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewCopyUser)
		}
	case "o":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewOpenURL)
		}
	case "s":
		return m.cycleSort()
	case "enter":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewDetail)
		}
	case "esc", "q":
		m.screen = screenVaultList
	}
	return m, nil
}

// withDetails runs then on it, first fetching its details with
// `pass-cli item view` if they haven't been loaded yet.
func (m Model) withDetails(it pass.Item, then viewAction) (tea.Model, tea.Cmd) {
	if it.Loaded {
		return m.afterView(it, then)
	}
	if then == viewDetail || then == viewEdit {
		m.screen = screenLoading
		m.loadingMsg = "Loading " + it.Content.Title + "..."
	}
	return m, viewItemCmd(it, then)
}

// afterView carries out then once it's details are available.
func (m Model) afterView(it pass.Item, then viewAction) (tea.Model, tea.Cmd) {
	l := it.Content.Content.Login
	switch then {
	case viewDetail:
		m.screen = screenItemDetail
		m.revealDetail = false
		m.totpCode = ""
		return m.startTOTP(it, true)
	case viewEdit:
		if l == nil {
			m.screen = screenItemList
			m.errMsg = "Only logins can be edited"
			return m, nil
		}
		m.editingItem = it
		m.form = newLoginForm(it, true)
		m.screen = screenItemEdit
		return m, m.form.Focus()
	case viewCopyPassword:
		return m.copySecretFor(it)
	case viewCopyUser:
		v := ""
		if l != nil {
			v = l.Email
			if v == "" {
				v = l.Username
			}
		}
		if v == "" {
			m.errMsg = "This item has no username or email"
			return m, nil
		}
		return m, copyToClipboardCmd("Username", v)
	case viewOpenURL:
		return m.openItemURL(it)
	}
	return m, nil
}

// ----- Item detail -----

func (m Model) viewItemDetail() string {
	it, ok := m.selectedItem()
	if !ok {
		return DimStyle.Render("No item selected.")
	}
	var b strings.Builder
	b.WriteString(TitleStyle.Render(it.Content.Title) + "\n\n")
	b.WriteString(itemFields(it, m.revealDetail, m.totpRow(), 0))
	help := "r reveal • c/u copy • o url • t/y TOTP • e edit • d delete • esc back • ? help"
	if it.Content.Content.Login == nil {
		help = "r reveal • c copy • d delete • esc back • ? help"
	}
	b.WriteString("\n" + HelpStyle.Render(help))
	return b.String()
}

// itemFields draws an item's details as label/value rows. totp is what to
// show on the TOTP row. If maxW is above 0, values are cut to fit that width.
func itemFields(it pass.Item, reveal bool, totp string, maxW int) string {
	rows := [][2]string{}
	rows = append(rows, [2]string{"Type", it.Type})
	if l := it.Content.Content.Login; l != nil {
		if l.Email != "" {
			rows = append(rows, [2]string{"Email", l.Email})
		}
		if l.Username != "" {
			rows = append(rows, [2]string{"Username", l.Username})
		}
		if l.Password != "" {
			pw := "••••••••"
			if reveal {
				pw = l.Password
			}
			rows = append(rows, [2]string{"Password", pw})
		}
		for i, u := range l.URLs {
			label := "URL"
			if i > 0 {
				label = ""
			}
			rows = append(rows, [2]string{label, u})
		}
		if l.TotpURI != "" {
			rows = append(rows, [2]string{"TOTP", totp})
		}
	}
	// Other item types, and custom fields on any item.
	fields := append(append([]pass.Field{}, it.Content.Content.Fields...), it.Content.ExtraFields...)
	for _, f := range fields {
		v := f.Value
		if f.Secret && !reveal {
			v = "••••••••"
		}
		rows = append(rows, [2]string{f.Label, v})
	}
	if it.Content.Note != "" {
		rows = append(rows, [2]string{"Note", it.Content.Note})
	}

	labelW := 10
	for _, r := range rows {
		labelW = max(labelW, min(lipgloss.Width(r[0]), 24))
	}
	var b strings.Builder
	for _, r := range rows {
		label := LabelStyle.Render(fmt.Sprintf("%-*s", labelW, truncate(r[0], labelW)))
		// Values with several lines, like notes and keys, line up under
		// the first. The narrow details pane shows only the first line.
		lines := strings.Split(strings.TrimRight(r[1], "\n"), "\n")
		if maxW > 0 {
			first := lines[0]
			if len(lines) > 1 {
				first += " …"
			}
			lines = []string{truncate(first, maxW-labelW-2)}
		}
		for i, line := range lines {
			if i > 0 {
				label = strings.Repeat(" ", labelW)
			}
			b.WriteString(label + "  " + ValueStyle.Render(line) + "\n")
		}
	}
	return b.String()
}

// copySecretFor copies an item's main secret: a login's password, or the
// card number, Wi-Fi password, private key or other secret of other types.
func (m Model) copySecretFor(it pass.Item) (Model, tea.Cmd) {
	if l := it.Content.Content.Login; l != nil {
		if l.Password == "" {
			m.errMsg = "This item has no password"
			return m, nil
		}
		return m, copySecretCmd("Password", l.Password)
	}
	if f, ok := it.Content.Content.PrimarySecret(); ok {
		return m, copySecretCmd(f.Label, f.Value)
	}
	m.errMsg = "This item has nothing secret to copy"
	return m, nil
}

func (m Model) keyItemDetail(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.screen = screenItemList
	case "r":
		return m.toggleReveal()
	case "c":
		if it, ok := m.selectedItem(); ok {
			return m.copySecretFor(it)
		}
	case "u":
		if it, ok := m.selectedItem(); ok {
			if l := it.Content.Content.Login; l != nil {
				v := l.Email
				if v == "" {
					v = l.Username
				}
				if v != "" {
					return m, copyToClipboardCmd("Username", v)
				}
			}
		}
	case "t":
		if it, ok := m.selectedItem(); ok {
			if l := it.Content.Content.Login; l != nil && l.TotpURI != "" {
				return m.refreshTOTP(it)
			}
		}
	case "o":
		if it, ok := m.selectedItem(); ok {
			return m.openItemURL(it)
		}
	case "y":
		if it, ok := m.selectedItem(); ok && m.totpCode != "" {
			_ = it
			return m, copySecretCmd("TOTP code", m.totpCode)
		}
	case "e":
		if it, ok := m.selectedItem(); ok {
			return m.withDetails(it, viewEdit)
		}
	case "d":
		if it, ok := m.selectedItem(); ok {
			m.editingItem = it
			m.screen = screenItemDeleteConfirm
		}
	}
	return m, nil
}

// ----- Item delete confirm -----

func (m Model) viewItemDeleteConfirm() string {
	var b strings.Builder
	b.WriteString(ErrorStyle.Render("Move this item to trash?") + "\n\n")
	b.WriteString(LabelStyle.Render("Title: ") + ValueStyle.Render(m.editingItem.Content.Title) + "\n")
	b.WriteString(LabelStyle.Render("Vault: ") + ValueStyle.Render(m.currentVault.Name) + "\n\n")
	b.WriteString(HelpStyle.Render("y confirm • n / esc cancel"))
	return b.String()
}

func (m Model) keyItemDeleteConfirm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		m.screen = screenLoading
		m.loadingMsg = "Trashing item..."
		return m, trashItemCmd(m.editingItem, m.currentVault.Name)
	case "n", "esc", "q":
		m.screen = screenItemDetail
	}
	return m, nil
}

// ----- Search (global) -----

func (m *Model) refreshSearch() {
	q := strings.ToLower(strings.TrimSpace(m.searchInput.Value()))
	m.searchResults = m.searchResults[:0]
	for vname, items := range m.searchAll {
		for _, it := range items {
			if q == "" || itemMatches(it, q) {
				m.searchResults = append(m.searchResults, searchHit{VaultName: vname, Item: it})
			}
		}
	}
	sort.Slice(m.searchResults, func(i, j int) bool {
		if m.searchResults[i].VaultName != m.searchResults[j].VaultName {
			return m.searchResults[i].VaultName < m.searchResults[j].VaultName
		}
		return m.searchResults[i].Item.Content.Title < m.searchResults[j].Item.Content.Title
	})
	if m.searchCursor >= len(m.searchResults) {
		m.searchCursor = 0
	}
}

func (m Model) viewSearch() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Search across all vaults") + "\n")
	b.WriteString(m.searchInput.View() + "\n\n")
	if !m.searchLoaded {
		b.WriteString("  " + m.spinner.View() + " Loading items...\n")
		return b.String()
	}
	if m.searchErr != "" {
		b.WriteString(ErrorStyle.Render("✖ Couldn't load your vaults: "+m.searchErr) + "\n")
		b.WriteString(HelpStyle.Render("esc home"))
		return b.String()
	}
	if len(m.searchFailed) > 0 {
		b.WriteString(WarnStyle.Render("⚠ Couldn't load, so not searched: "+strings.Join(m.searchFailed, ", ")) + "\n\n")
	}
	if len(m.searchResults) == 0 {
		b.WriteString(DimStyle.Render("  (no matches)") + "\n")
	} else {
		start, end := m.visibleWindow(m.searchCursor, len(m.searchResults), 12)
		vaultW, titleW := 20, 36
		if m.width > 100 {
			titleW = m.width / 2
		}
		header := "  " + pad("Vault", vaultW) + "  " + pad("Title", titleW) + "  Type"
		b.WriteString(DimStyle.Render(" "+header) + "\n")
		for i := start; i < end; i++ {
			hit := m.searchResults[i]
			line := pad(truncate(hit.VaultName, vaultW), vaultW) + "  " +
				pad(truncate(hit.Item.Content.Title, titleW), titleW) + "  " +
				truncate(hit.Item.Type, 12)
			b.WriteString(m.menuLine(screenSearch, i, line, i == m.searchCursor))
		}
		b.WriteString(DimStyle.Render(fmt.Sprintf("\n  %d match(es)", len(m.searchResults))) + "\n")
	}
	b.WriteString(HelpStyle.Render("type to filter • ↑/↓ • enter open • c copy password • esc home"))
	return b.String()
}

// setVaults stores a freshly loaded vault list, keeping the cursor on the
// same vault if it's still there.
func (m *Model) setVaults(vaults []pass.Vault) {
	selected := ""
	if m.vaultsCursor < len(m.vaults) {
		selected = m.vaults[m.vaultsCursor].Name
	}
	m.vaults = vaults
	m.vaultsCursor = 0
	for i, v := range vaults {
		if v.Name == selected {
			m.vaultsCursor = i
			break
		}
	}
}

// openSearchHit shows a search result in its vault: the vault's item list
// (already loaded by search) with the item selected, then the item's details.
// esc from the details goes back to that list.
func (m Model) openSearchHit(hit searchHit) (tea.Model, tea.Cmd) {
	m.searchInput.Blur()
	m.currentVault = pass.Vault{Name: hit.VaultName}
	for _, v := range m.searchVaults {
		if v.Name == hit.VaultName {
			m.currentVault = v
			break
		}
	}
	m.items = m.searchAll[hit.VaultName]
	m.filterMode = false
	m.itemFilter.Blur()
	m.itemFilter.SetValue("")
	m.applyItemFilter()
	m.selectItem(hit.Item.ItemID)
	if it, ok := m.selectedItemOnList(); ok {
		return m.withDetails(it, viewDetail)
	}
	m.screen = screenItemList
	return m, nil
}

// selectItem moves the item-list cursor to the item with the given ID, if
// it's among the visible items. It reports whether it was found.
func (m *Model) selectItem(itemID string) bool {
	for visIdx, idx := range m.itemsFiltered {
		if m.items[idx].ItemID == itemID {
			m.itemsCursor = visIdx
			return true
		}
	}
	return false
}

// selectedItemOnList returns the item under the list cursor, whatever screen
// is showing.
func (m Model) selectedItemOnList() (pass.Item, bool) {
	if m.itemsCursor >= len(m.itemsFiltered) {
		return pass.Item{}, false
	}
	return m.items[m.itemsFiltered[m.itemsCursor]], true
}

func (m Model) keySearch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenHome
		m.searchInput.Blur()
		return m, nil
	case "up":
		if m.searchCursor > 0 {
			m.searchCursor--
		}
		return m, nil
	case "down":
		if m.searchCursor < len(m.searchResults)-1 {
			m.searchCursor++
		}
		return m, nil
	case "enter":
		if m.searchCursor < len(m.searchResults) {
			return m.openSearchHit(m.searchResults[m.searchCursor])
		}
		return m, nil
	case "c":
		if m.searchCursor < len(m.searchResults) {
			return m.withDetails(m.searchResults[m.searchCursor].Item, viewCopyPassword)
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	m.refreshSearch()
	return m, cmd
}

// ----- Generate password (choose) -----

var generateOptions = []string{"Random Password", "Passphrase", "Back"}

func (m Model) viewGenerateChoose() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Generate Password") + "\n\n")
	for i, opt := range generateOptions {
		b.WriteString(m.menuLine(screenGenerateChoose, i, opt, i == m.genChooseCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ • enter • esc home • ? help"))
	return b.String()
}

func (m Model) keyGenerateChoose(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.genChooseCursor > 0 {
			m.genChooseCursor--
		}
	case "down", "j":
		if m.genChooseCursor < len(generateOptions)-1 {
			m.genChooseCursor++
		}
	case "esc", "q":
		m.screen = screenHome
	case "enter":
		switch generateOptions[m.genChooseCursor] {
		case "Random Password":
			m.genRandom = newGenRandomForm(m.cfg.PasswordLen())
			m.screen = screenGenerateRandom
			return m, m.genRandom.Focus()
		case "Passphrase":
			m.genPassphrase = newGenPassphraseForm()
			m.screen = screenGeneratePassphrase
			return m, m.genPassphrase.Focus()
		case "Back":
			m.screen = screenHome
		}
	}
	return m, nil
}

func (m Model) viewGenerateResult() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Generated Password") + "\n\n")
	b.WriteString(BoxStyle.Render(StrongStyle.Render(m.genPassword)) + "\n")
	if m.genScore != "" {
		style := WarnStyle
		switch {
		case strings.HasPrefix(m.genScore, "Strong"):
			style = SuccessStyle
		case strings.HasPrefix(m.genScore, "Weak"):
			style = ErrorStyle
		}
		b.WriteString("\n" + LabelStyle.Render("Strength: ") + style.Render(m.genScore) + "\n")
	}
	b.WriteString("\n" + HelpStyle.Render("c copy • r generate again • esc back • ? help"))
	return b.String()
}

func (m Model) keyGenerateResult(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "c", "y":
		return m, copySecretCmd("Password", m.genPassword)
	case "r":
		m.screen = screenGenerateChoose
	case "esc", "q":
		m.screen = screenHome
	}
	return m, nil
}

// ----- User info -----

func (m Model) viewUserInfo() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Proton Pass User Info") + "\n\n")
	if len(m.userInfo) == 0 {
		b.WriteString(DimStyle.Render("(no information)") + "\n")
	} else {
		keys := make([]string, 0, len(m.userInfo))
		for k := range m.userInfo {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		labelW := 4
		for _, k := range keys {
			if len(k) > labelW {
				labelW = len(k)
			}
		}
		for _, k := range keys {
			v := m.userInfo[k]
			b.WriteString(LabelStyle.Render(fmt.Sprintf("%-*s", labelW, k)) + "  " + ValueStyle.Render(formatValue(v)) + "\n")
		}
	}
	b.WriteString("\n" + HelpStyle.Render("esc back • ? help"))
	return b.String()
}

func formatValue(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%v", t)
	case bool:
		if t {
			return "yes"
		}
		return "no"
	case nil:
		return "—"
	default:
		return fmt.Sprintf("%v", t)
	}
}

func (m Model) keyUserInfo(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "enter":
		m.screen = screenHome
	}
	return m, nil
}

// ----- Logout confirm -----

var logoutOptions = []string{"Yes, log out", "Cancel"}

func (m Model) viewLogoutConfirm() string {
	var b strings.Builder
	b.WriteString(WarnStyle.Render("Log out of Proton Pass CLI?") + "\n\n")
	for i, opt := range logoutOptions {
		b.WriteString(m.menuLine(screenLogoutConfirm, i, opt, i == m.logoutCursor))
	}
	b.WriteString(HelpStyle.Render("↑/↓ • enter • esc cancel"))
	return b.String()
}

func (m Model) keyLogoutConfirm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.logoutCursor > 0 {
			m.logoutCursor--
		}
	case "down", "j":
		if m.logoutCursor < len(logoutOptions)-1 {
			m.logoutCursor++
		}
	case "esc", "n", "q":
		m.screen = screenHome
	case "enter":
		if logoutOptions[m.logoutCursor] == "Yes, log out" {
			m.screen = screenLoading
			m.loadingMsg = "Logging out..."
			return m, logoutCmd()
		}
		m.screen = screenHome
	}
	return m, nil
}

// ----- Helpers -----

// itemListReserved is how many screen lines the item list's header, footer
// and other text take up, leaving the rest for rows.
func (m Model) itemListReserved() int {
	if m.filterMode || m.itemFilter.Value() != "" {
		return 11
	}
	return 10
}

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
