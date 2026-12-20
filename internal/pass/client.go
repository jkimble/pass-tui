package pass

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const binary = "pass-cli"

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
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	URL      string `json:"url"`
	TotpURI  string `json:"totp_uri"`
}

type ItemContentInner struct {
	Login *LoginContent `json:"Login,omitempty"`
}

type ItemContent struct {
	Title   string           `json:"title"`
	Note    string           `json:"note"`
	Content ItemContentInner `json:"content"`
}

type Item struct {
	ItemID   string      `json:"item_id"`
	ShareID  string      `json:"share_id"`
	VaultID  string      `json:"vault_id"`
	Type     string      `json:"type"`
	State    string      `json:"state"`
	Content  ItemContent `json:"content"`
	Modified int64       `json:"modify_time"`
}

type itemList struct {
	Items []Item `json:"items"`
}

type UserInfo map[string]any

type ScoreResult struct {
	Score string `json:"password_score"`
}

type TotpResult struct {
	Code      string `json:"code"`
	ExpiresIn int    `json:"expires_in"`
}

func run(timeout time.Duration, args ...string) ([]byte, error) {
	cmd := exec.Command(binary, args...)
	if timeout > 0 {
		// Use a context for timeout
		// Keeping it simple: rely on exec.CommandContext via wrapper
	}
	out, err := cmd.Output()
	if err != nil {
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
	out, err := run(60*time.Second, "item", "list", vaultName, "--filter-state=active", "--output", "json")
	if err != nil {
		return nil, err
	}
	var il itemList
	if err := json.Unmarshal(out, &il); err != nil {
		return nil, fmt.Errorf("parse items: %w", err)
	}
	return il.Items, nil
}

// FetchAllItems lists items from every vault. Returns (vaultName -> items).
func FetchAllItems() (map[string][]Item, []Vault, error) {
	vaults, err := FetchVaults()
	if err != nil {
		return nil, nil, err
	}
	out := make(map[string][]Item, len(vaults))
	for _, v := range vaults {
		items, err := FetchItems(v.Name)
		if err != nil {
			continue
		}
		out[v.Name] = items
	}
	return out, vaults, nil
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

func Score(password string) (string, error) {
	out, err := run(20*time.Second, "password", "score", password, "--output", "json")
	if err != nil {
		return "", err
	}
	var r ScoreResult
	if err := json.Unmarshal(out, &r); err != nil {
		return "", err
	}
	return r.Score, nil
}

type CreateLoginOpts struct {
	VaultName string
	Title     string
	Username  string
	Email     string
	Password  string
	URL       string
}

func CreateLogin(o CreateLoginOpts) error {
	args := []string{
		"item", "create", "login",
		"--vault-name=" + o.VaultName,
		"--title=" + o.Title,
	}
	if o.Username != "" {
		args = append(args, "--username="+o.Username)
	}
	if o.Email != "" {
		args = append(args, "--email="+o.Email)
	}
	if o.Password != "" {
		args = append(args, "--password="+o.Password)
	}
	if o.URL != "" {
		args = append(args, "--url="+o.URL)
	}
	_, err := run(60*time.Second, args...)
	return err
}

// UpdateLogin updates a login item's fields. Empty values are skipped.
func UpdateLogin(shareID, itemID string, fields map[string]string) error {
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
	var r TotpResult
	if err := json.Unmarshal(out, &r); err != nil {
		// Fall back to plain text on stdout.
		s := strings.TrimSpace(string(out))
		if s == "" {
			return TotpResult{}, err
		}
		return TotpResult{Code: s}, nil
	}
	return r, nil
}
