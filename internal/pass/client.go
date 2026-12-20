package pass

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"
)

// binary is the pass-cli executable; a var so tests can point it at a fake.
var binary = "pass-cli"

type Vault struct {
	VaultID string `json:"vault_id"`
	ShareID string `json:"share_id"`
	Name    string `json:"name"`
	Count   int    `json:"items_count"`
}

type vaultList struct {
	Vaults []Vault `json:"vaults"`
}

type LoginContent struct {
	Username string   `json:"username"`
	Email    string   `json:"email"`
	Password string   `json:"password"`
	URLs     []string `json:"urls"`
	TotpURI  string   `json:"totp_uri"`
}

// URL returns the login's first URL, or "" if it has none.
func (l LoginContent) URL() string {
	if len(l.URLs) == 0 {
		return ""
	}
	return l.URLs[0]
}

// ItemContentInner is in fields.go.

type ItemContent struct {
	Title       string           `json:"title"`
	Note        string           `json:"note"`
	Content     ItemContentInner `json:"content"`
	ExtraFields FieldList        `json:"extra_fields"`
}

// Item is one entry from `pass-cli item list --output json`. The list output
// is flat and has no login details (usernames, passwords, URLs, notes, TOTP);
// those come from `item view`, so Content stays empty until that is added.
// Only fields Pass TUI uses are declared; unknown fields are ignored.
type Item struct {
	ItemID      string      `json:"id"`
	ShareID     string      `json:"share_id"`
	VaultID     string      `json:"vault_id"`
	State       string      `json:"state"`
	Title       string      `json:"title"`
	Type        string      `json:"item_type"`
	LastUseTime string      `json:"last_use_time"`
	Content     ItemContent `json:"-"`
	// Loaded is true once Content has been filled in by ViewItem.
	Loaded bool `json:"-"`
}

type itemList struct {
	Items []Item `json:"items"`
}

type UserInfo map[string]any

type TotpResult struct {
	Code      string `json:"code"`
	ExpiresIn int    `json:"expires_in"`
}

func run(timeout time.Duration, args ...string) ([]byte, error) {
	return runWithInput(timeout, nil, args...)
}

// runWithInput runs pass-cli with args, writing stdin (if non-nil) to the
// process's standard input. A timeout > 0 kills the process once it elapses.
func runWithInput(timeout time.Duration, stdin []byte, args ...string) ([]byte, error) {
	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, binary, args...)
	// If pass-cli leaves child processes holding stdout open after being
	// killed, don't wait on them forever.
	cmd.WaitDelay = 2 * time.Second
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	out, err := cmd.Output()
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, fmt.Errorf("pass-cli timed out after %s", timeout)
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			msg := strings.TrimSpace(string(ee.Stderr))
			if msg == "" {
				msg = err.Error()
			}
			return nil, fmt.Errorf("pass-cli: %s", msg)
		}
		return nil, fmt.Errorf("pass-cli: %w", err)
	}
	return out, nil
}

// IsLoggedIn returns true if pass-cli reports an active session.
func IsLoggedIn() bool {
	out, err := run(20*time.Second, "info")
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) != ""
}

// Login runs the interactive pass-cli login. The caller must release the TTY.
func Login() error {
	cmd := exec.Command(binary, "login")
	// Inherit stdio so the user can complete the web/OAuth flow.
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	return cmd.Run()
}

// Logout terminates the current pass-cli session.
func Logout() error {
	_, err := run(20*time.Second, "logout")
	return err
}

// FetchVaults lists all vaults.
func FetchVaults() ([]Vault, error) {
	out, err := run(60*time.Second, "vault", "list", "--output", "json")
	if err != nil {
		return nil, err
	}
	var vl vaultList
	if err := json.Unmarshal(out, &vl); err != nil {
		return nil, fmt.Errorf("parse vaults: %w", err)
	}
	return vl.Vaults, nil
}

// FetchItems lists active items in a vault.
func FetchItems(vaultName string) ([]Item, error) {
	return fetchItemsInState(vaultName, "active")
}

// FetchTrashedItems lists the items in a vault's trash.
func FetchTrashedItems(vaultName string) ([]Item, error) {
	return fetchItemsInState(vaultName, "trashed")
}

func fetchItemsInState(vaultName, state string) ([]Item, error) {
	out, err := run(60*time.Second, "item", "list", vaultName, "--filter-state="+state, "--output", "json")
	if err != nil {
		return nil, err
	}
	return parseItems(out)
}

// parseItems decodes `pass-cli item list --output json` output.
func parseItems(out []byte) ([]Item, error) {
	var il itemList
	if err := json.Unmarshal(out, &il); err != nil {
		return nil, fmt.Errorf("parse items: %w", err)
	}
	for i := range il.Items {
		il.Items[i].Content.Title = il.Items[i].Title
	}
	return il.Items, nil
}

// viewResult is the shape of `pass-cli item view --output json`:
// {"item": {"id", "share_id", "vault_id", "content": {...}, ...}, "attachments": []}.
type viewResult struct {
	Item struct {
		ID          string      `json:"id"`
		ShareID     string      `json:"share_id"`
		VaultID     string      `json:"vault_id"`
		State       string      `json:"state"`
		LastUseTime string      `json:"last_use_time"`
		Content     ItemContent `json:"content"`
	} `json:"item"`
}

// ViewItem fetches one item's full details, including login fields.
func ViewItem(shareID, itemID string) (Item, error) {
	out, err := run(30*time.Second,
		"item", "view",
		"--share-id="+shareID,
		"--item-id="+itemID,
		"--output", "json",
	)
	if err != nil {
		return Item{}, err
	}
	return parseView(out)
}

// parseView decodes `pass-cli item view --output json` output.
func parseView(out []byte) (Item, error) {
	var v viewResult
	if err := json.Unmarshal(out, &v); err != nil {
		return Item{}, fmt.Errorf("parse item: %w", err)
	}
	it := v.Item
	return Item{
		ItemID:      it.ID,
		ShareID:     it.ShareID,
		VaultID:     it.VaultID,
		State:       it.State,
		Title:       it.Content.Title,
		LastUseTime: it.LastUseTime,
		Content:     it.Content,
		Loaded:      true,
	}, nil
}

// FetchAllItems lists items from every vault. Returns (vaultName -> items).
// maxParallel caps how many pass-cli processes FetchAllItems runs at once,
// so a large account doesn't flood pass-cli or Proton's servers.
const maxParallel = 4

// AllItems is every vault's items, as loaded by FetchAllItems.
type AllItems struct {
	Vaults []Vault
	Items  map[string][]Item // keyed by vault name
	Failed []string          // vaults whose items couldn't be loaded
}

// FetchAllItems lists the items in every vault. Vaults are loaded in
// parallel, up to maxParallel at a time. A vault that fails to load is listed
// in Failed instead of failing the whole search; err is only set if the vault
// list itself can't be loaded.
func FetchAllItems() (AllItems, error) {
	vaults, err := FetchVaults()
	if err != nil {
		return AllItems{}, err
	}
	return fetchItemsFor(vaults), nil
}

func fetchItemsFor(vaults []Vault) AllItems {
	type result struct {
		vault string
		items []Item
		err   error
	}
	results := make(chan result, len(vaults))
	slots := make(chan struct{}, maxParallel)
	var wg sync.WaitGroup
	for _, v := range vaults {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			slots <- struct{}{}        // wait for a free slot
			defer func() { <-slots }() // free it when done
			items, err := FetchItems(name)
			results <- result{vault: name, items: items, err: err}
		}(v.Name)
	}
	wg.Wait()
	close(results)

	all := AllItems{Vaults: vaults, Items: make(map[string][]Item, len(vaults))}
	for r := range results {
		if r.err != nil {
			all.Failed = append(all.Failed, r.vault)
			continue
		}
		all.Items[r.vault] = r.items
	}
	sort.Strings(all.Failed)
	return all
}

func FetchUserInfo() (UserInfo, error) {
	out, err := run(20*time.Second, "user", "info", "--output", "json")
	if err != nil {
		return nil, err
	}
	var info UserInfo
	if err := json.Unmarshal(out, &info); err != nil {
		return nil, fmt.Errorf("parse user info: %w", err)
	}
	return info, nil
}

type GenerateRandomOpts struct {
	Length    int
	Numbers   bool
	Symbols   bool
	Uppercase bool
}

func boolFlag(name string, v bool) string {
	if v {
		return fmt.Sprintf("--%s=true", name)
	}
	return fmt.Sprintf("--%s=false", name)
}

func GenerateRandom(o GenerateRandomOpts) (string, error) {
	args := []string{
		"password", "generate", "random",
		fmt.Sprintf("--length=%d", o.Length),
		boolFlag("numbers", o.Numbers),
		boolFlag("symbols", o.Symbols),
		boolFlag("uppercase", o.Uppercase),
	}
	out, err := run(20*time.Second, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

type GeneratePassphraseOpts struct {
	Count      int
	Separator  string
	Capitalize bool
	Numbers    bool
}

func GeneratePassphrase(o GeneratePassphraseOpts) (string, error) {
	args := []string{
		"password", "generate", "passphrase",
		fmt.Sprintf("--count=%d", o.Count),
		fmt.Sprintf("--separator=%s", o.Separator),
		boolFlag("capitalize", o.Capitalize),
		boolFlag("numbers", o.Numbers),
	}
	out, err := run(20*time.Second, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

type CreateLoginOpts struct {
	VaultName string
	Title     string
	Username  string
	Email     string
	Password  string
	URL       string
}

// loginTemplate is the JSON `pass-cli item create login --from-template`
// reads, matching the shape `--get-template` prints.
type loginTemplate struct {
	Title       string   `json:"title"`
	Username    *string  `json:"username"`
	Email       *string  `json:"email"`
	Password    *string  `json:"password"`
	TotpURI     *string  `json:"totp_uri"`
	URLs        []string `json:"urls"`
	ExtraFields []any    `json:"extra_fields"`
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// loginTemplateJSON builds the template for a new login.
func loginTemplateJSON(o CreateLoginOpts) ([]byte, error) {
	t := loginTemplate{
		Title:       o.Title,
		Username:    optional(o.Username),
		Email:       optional(o.Email),
		Password:    optional(o.Password),
		URLs:        []string{},
		ExtraFields: []any{},
	}
	if o.URL != "" {
		t.URLs = []string{o.URL}
	}
	return json.Marshal(t)
}

// CreateLogin creates a login. The details go to pass-cli as a JSON template
// on standard input, never as command-line arguments, so the password can't
// be seen by other users in the process list.
func CreateLogin(o CreateLoginOpts) error {
	data, err := loginTemplateJSON(o)
	if err != nil {
		return err
	}
	_, err = runWithInput(60*time.Second, data,
		"item", "create", "login",
		"--vault-name="+o.VaultName,
		"--from-template", "-",
	)
	return err
}

// UpdateLogin updates a login item's fields. Empty values are skipped.
func UpdateLogin(shareID, itemID string, fields map[string]string) error {
	// pass-cli only accepts new values as command-line arguments, which other
	// users can see in the process list, so never send a password this way.
	if _, ok := fields["password"]; ok {
		return errors.New("changing a password isn't supported; use the Proton Pass app")
	}
	args := []string{
		"item", "update",
		"--share-id=" + shareID,
		"--item-id=" + itemID,
	}
	for k, v := range fields {
		args = append(args, "--field="+k+"="+v)
	}
	_, err := run(60*time.Second, args...)
	return err
}

// TrashItem moves an item to the trash.
func TrashItem(shareID, itemID, vaultName, title string) error {
	args := []string{"item", "trash"}
	if shareID != "" && itemID != "" {
		args = append(args, "--share-id="+shareID, "--item-id="+itemID)
	} else {
		args = append(args, "--vault-name="+vaultName, "--item-title="+title)
	}
	_, err := run(30*time.Second, args...)
	return err
}

// UntrashItem restores an item from the trash.
func UntrashItem(shareID, itemID string) error {
	_, err := run(30*time.Second, "item", "untrash", "--share-id="+shareID, "--item-id="+itemID)
	return err
}

// noteTemplate is the JSON `pass-cli item create note --from-template` reads,
// matching the shape `--get-template` prints.
type noteTemplate struct {
	Title       string  `json:"title"`
	Note        *string `json:"note"`
	ExtraFields []any   `json:"extra_fields"`
}

func noteTemplateJSON(title, note string) ([]byte, error) {
	return json.Marshal(noteTemplate{Title: title, Note: optional(note), ExtraFields: []any{}})
}

// CreateNote creates a note. Like CreateLogin, the content goes to pass-cli
// on standard input instead of as command-line arguments.
func CreateNote(vaultName, title, note string) error {
	data, err := noteTemplateJSON(title, note)
	if err != nil {
		return err
	}
	_, err = runWithInput(60*time.Second, data,
		"item", "create", "note",
		"--vault-name="+vaultName,
		"--from-template", "-",
	)
	return err
}

// CreateFromTemplate creates an item of the given pass-cli type ("credit-card",
// "wifi", "identity") from a template shaped like `--get-template` prints.
// It goes on standard input, so card numbers, PINs and passwords never
// appear in the process list.
func CreateFromTemplate(itemType, vaultName string, template map[string]any) error {
	data, err := json.Marshal(template)
	if err != nil {
		return err
	}
	_, err = runWithInput(60*time.Second, data,
		"item", "create", itemType,
		"--vault-name="+vaultName,
		"--from-template", "-",
	)
	return err
}

// SSHKeyTypes are the key types `pass-cli item create ssh-key generate`
// accepts.
var SSHKeyTypes = []string{"ed25519", "rsa4096", "rsa2048"}

// GenerateSSHKey has pass-cli generate an SSH key and save it as an item.
// None of the arguments are secret: the key is made by pass-cli itself.
// Passphrases aren't offered, since pass-cli asks for those interactively.
func GenerateSSHKey(vaultName, title, keyType, comment string) error {
	args := []string{
		"item", "create", "ssh-key", "generate",
		"--vault-name=" + vaultName,
		"--title=" + title,
		"--key-type=" + keyType,
	}
	if comment != "" {
		args = append(args, "--comment="+comment)
	}
	_, err := run(60*time.Second, args...)
	return err
}

// ItemTOTP requests a current TOTP code for the given item.
func ItemTOTP(shareID, itemID string) (TotpResult, error) {
	out, err := run(20*time.Second,
		"item", "totp",
		"--share-id="+shareID,
		"--item-id="+itemID,
		"--output", "json",
	)
	if err != nil {
		return TotpResult{}, err
	}
	return parseTOTP(out)
}

// parseTOTP pulls the code out of `pass-cli item totp` output. The JSON
// format isn't known yet, so it accepts any JSON containing a 6-8 digit
// string, or plain text that is one.
func parseTOTP(out []byte) (TotpResult, error) {
	var v any
	if err := json.Unmarshal(out, &v); err == nil {
		if code, ok := findCode(v); ok {
			return TotpResult{Code: code}, nil
		}
	}
	if s := strings.TrimSpace(string(out)); isCode(s) {
		return TotpResult{Code: s}, nil
	}
	return TotpResult{}, errors.New("couldn't find a TOTP code in pass-cli's output")
}

func findCode(v any) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, isCode(t)
	case map[string]any:
		for _, val := range t {
			if code, ok := findCode(val); ok {
				return code, true
			}
		}
	case []any:
		for _, val := range t {
			if code, ok := findCode(val); ok {
				return code, true
			}
		}
	}
	return "", false
}

func isCode(s string) bool {
	if len(s) < 6 || len(s) > 8 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
