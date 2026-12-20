package main

import (
	"fmt"
	"os"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/jkimble/pass-tui/internal/config"
	"github.com/jkimble/pass-tui/internal/pass"
	"github.com/jkimble/pass-tui/internal/ui"
)

var rootCmd = &cobra.Command{
	Use:   "pass-tui",
	Short: "Terminal UI for the Proton Pass CLI",
	Long: `Pass TUI is an interactive Bubble Tea interface that wraps the official
Proton Pass CLI (pass-cli). It provides guided flows for browsing vaults,
viewing/searching items, generating passwords, and managing logins.`,
	RunE: launch,
}

var launchCmd = &cobra.Command{
	Use:   "launch",
	Short: "Start the interactive TUI (Home)",
	RunE:  launch,
}

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Jump straight into the search screen",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runTUI(ui.WithStartScreen(ui.StartSearch))
	},
}

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Jump straight into the password generator",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runTUI(ui.WithStartScreen(ui.StartGenerate))
	},
}

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Jump straight into user info",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runTUI(ui.WithStartScreen(ui.StartUserInfo))
	},
}

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Log out of the Proton Pass CLI",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !pass.IsLoggedIn() {
			fmt.Println("You are not logged in.")
			return nil
		}
		if err := pass.Logout(); err != nil {
			return err
		}
		fmt.Println("Logged out successfully.")
		return nil
	},
}

func launch(cmd *cobra.Command, args []string) error {
	return runTUI()
}

func runTUI(opts ...ui.Option) error {
	if _, err := exec.LookPath("pass-cli"); err != nil {
		return fmt.Errorf("pass-cli is not installed or not on PATH.\nSee https://protonpass.github.io/pass-cli/get-started/installation/")
	}
	// A missing or unreadable settings file means defaults, and the mouse
	// question gets asked (again).
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Config{}
	}
	opts = append(opts, ui.WithConfig(cfg, config.Save))

	programOpts := []tea.ProgramOption{tea.WithAltScreen()}
	if cfg.Mouse != nil && *cfg.Mouse {
		programOpts = append(programOpts, tea.WithMouseCellMotion())
	}
	model := ui.NewModelWithOptions(opts...)
	p := tea.NewProgram(model, programOpts...)
	final, err := p.Run()
	// Don't leave a copied password on the clipboard after quitting early.
	if m, ok := final.(ui.Model); ok {
		m.ClearClipboardOnExit()
	}
	return err
}

func main() {
	rootCmd.AddCommand(launchCmd, searchCmd, generateCmd, userCmd, logoutCmd)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
