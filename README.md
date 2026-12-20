# Pass TUI

A fast, keyboard-driven terminal UI for the [Proton Pass CLI](https://protonpass.github.io/pass-cli/). Browse vaults, search items, get TOTP codes, generate passwords and manage logins.

It runs `pass-cli` for everything and saves nothing itself. Tested against Proton Pass CLI 2.8.2 on macOS. Not affiliated with Proton AG.

## Install

Install the [Proton Pass CLI](https://protonpass.github.io/pass-cli/get-started/installation/), then Pass TUI (needs Go 1.26+):

```bash
brew install protonpass/tap/pass-cli
go install github.com/jkimble/pass-tui-go/cmd/pass-tui@latest
```

## Use it

Run `pass-tui`. If you aren't logged in, it offers to log you in. `pass-tui search`, `generate` and `user` open those screens directly, and `pass-tui logout` logs you out.

Each screen lists its keys at the bottom. The main ones:

| Key      | What it does                         |
| -------- | ------------------------------------ |
| `/`      | Filter a vault's items               |
| `r`      | Show or hide passwords               |
| `c`, `u` | Copy the password or username        |
| `t`, `y` | Get the TOTP code, copy it           |
| `n`, `e` | Create or edit a login               |
| `d`      | Move an item to the trash            |
| `esc`    | Go back                              |

Pass TUI can only create and edit logins, not other item types, and can't restore items from the trash.

## Development

```bash
git clone https://github.com/jkimble/pass-tui-go.git && cd pass-tui-go
go build -o pass-tui ./cmd/pass-tui
```

Use `go build -trimpath` for binaries you share, so your local paths aren't included.

## License

MIT. See [LICENSE](LICENSE).
