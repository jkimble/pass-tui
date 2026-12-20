<img src=".github/logo.svg" alt="Pass TUI logo" width="64">

# Pass TUI

A fast, keyboard-driven terminal UI for the [Proton Pass CLI](https://protonpass.github.io/pass-cli/). Browse vaults, search items, get TOTP codes, generate passwords and manage your items.

It runs `pass-cli` for everything and saves nothing itself. Tested against Proton Pass CLI 2.8.2 on macOS. Not affiliated with Proton AG.

## Install

Install the [Proton Pass CLI](https://protonpass.github.io/pass-cli/get-started/installation/) first:

```bash
brew install protonpass/tap/pass-cli
```

Then download Pass TUI for macOS or Linux from [Releases](https://github.com/jkimble/pass-tui/releases), unpack it and put `pass-tui` on your `PATH`. If macOS says it can't check the app for malware, run `xattr -d com.apple.quarantine pass-tui` once. Or, with Go 1.26+:

```bash
go install github.com/jkimble/pass-tui/cmd/pass-tui@latest
```

`pass-tui --version` shows which version you have.

## Use it

Run `pass-tui`. If you aren't logged in, it offers to log you in. `pass-tui search`, `generate` and `user` open those screens directly, and `pass-tui logout` logs you out.

Each screen lists its keys at the bottom, and `?` shows them all. Mouse support is optional: Pass TUI asks the first time you run it, and you can change it in Settings. The main keys:

| Key      | What it does                                 |
| -------- | -------------------------------------------- |
| `/`      | Filter a vault's items                       |
| `s`      | Sort by name or by last used                 |
| `enter`  | Open an item's details                       |
| `c`, `u` | Copy the password, or the username           |
| `o`      | Open the item's URL in your browser          |
| `n`      | Create an item                               |
| `e`      | Edit a login                                 |
| `d`, `t` | Move an item to the trash, or open the trash |
| `esc`    | Go back                                      |

On the details screen, `r` shows or hides the password, and `t` and `y` get and copy the TOTP code. In the trash, `r` restores an item.

Settings has the generated password length, how long copied passwords stay on the clipboard, and the sort order.

Pass TUI creates logins, notes, credit cards, Wi-Fi networks, identities and SSH keys, shows every item type, and edits logins. Custom items can be viewed but not created. To change a password, use the Proton Pass app: `pass-cli` only takes new passwords as command-line arguments, which other users on your machine could see.

## Development

```bash
git clone https://github.com/jkimble/pass-tui.git && cd pass-tui
go build -o pass-tui ./cmd/pass-tui
```

Use `go build -trimpath` for binaries you share, so your local paths aren't included.

## License

MIT. See [LICENSE](LICENSE).
