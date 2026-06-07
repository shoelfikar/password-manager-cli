package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/shoelfikar/password-manager/internal/storage"
	"github.com/shoelfikar/password-manager/internal/ui"
	"github.com/spf13/cobra"
)

var (
	store *storage.Storage

	// Build metadata, populated by Execute from main's ldflags-injected vars.
	// Consumed by versionCmd and surfaced via `passmanager --version`.
	buildVersion = "dev"
	buildSHA     = "none"
)

// errSilentExit signals Execute to exit non-zero without re-rendering an error
// (the command already printed its own styled message).
var errSilentExit = errors.New("silent exit")

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "passmanager",
	Short: "A secure password manager CLI",
	Long: `Password Manager is a secure CLI tool for managing your credentials.
All passwords are encrypted with AES-256-GCM encryption.`,
	// Errors are rendered by ui.Error in Execute(); usage on RunE errors is noise.
	SilenceErrors: true,
	SilenceUsage:  true,
	// Accept arbitrary args so unknown/typo commands fall through to RunE (which
	// prints help) instead of Cobra's bare "unknown command" error. Valid
	// subcommands are still dispatched before RunE is reached.
	Args: cobra.ArbitraryArgs,
	// Gate every command tagged requiresVault behind an existing vault, so no
	// data command can prompt for a master password before `init`.
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Annotations["requiresVault"] != "true" {
			return nil
		}
		if !store.VaultExists() {
			ui.Warn("No vault found yet.")
			ui.Subtle("Run 'passmanager init' to create your encrypted vault.")
			return errSilentExit
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			ui.Warn("Unknown command: %q", args[0])
			fmt.Println()
			_ = cmd.Help()
			return errSilentExit // typo'd command: show help but exit non-zero
		}
		return cmd.Help()
	},
}

// styledHelp renders Cobra help through the ui layer. It is inherited by every
// subcommand, so `passmanager --help` and `passmanager <cmd> --help` share one
// polished layout.
func styledHelp(cmd *cobra.Command, _ []string) {
	title := " " + cmd.CommandPath() + " "
	if !cmd.HasParent() {
		title = " 🔐  Password Manager "
	}

	description := cmd.Long
	if description == "" {
		description = cmd.Short
	}

	usage := cmd.UseLine()
	if cmd.HasAvailableSubCommands() {
		usage = cmd.CommandPath() + " [command] [flags]"
	}

	// Split registered commands from Cobra's built-ins (help, completion).
	var core, extra [][2]string
	for _, c := range cmd.Commands() {
		if !c.IsAvailableCommand() && c.Name() != "help" {
			continue
		}
		item := [2]string{c.Name(), c.Short}
		switch c.Name() {
		case "help", "completion":
			extra = append(extra, item)
		default:
			core = append(core, item)
		}
	}
	sections := []ui.HelpSection{
		{Heading: "COMMANDS", Items: core},
		{Heading: "ADDITIONAL", Items: extra},
	}

	var footer string
	if cmd.HasAvailableSubCommands() {
		footer = fmt.Sprintf("Run \"%s <command> --help\" for details on a command.", cmd.CommandPath())
	}

	fmt.Println(ui.HelpView(title, description, usage, cmd.Example, sections, cmd.Flags().FlagUsages(), footer))
}

// Execute executes the root command. version and sha are the build metadata
// injected into main via ldflags; they drive `passmanager version` and the
// built-in `--version` flag.
func Execute(version, sha string) {
	buildVersion = version
	buildSHA = sha
	rootCmd.Version = version
	if err := rootCmd.Execute(); err != nil {
		if !errors.Is(err, errSilentExit) {
			ui.Error(err)
		}
		os.Exit(1)
	}
}

func init() {
	// Preserve registration order (logical flow) instead of alphabetical.
	cobra.EnableCommandSorting = false

	// Render help through the ui layer for every command.
	rootCmd.SetHelpFunc(styledHelp)

	// `passmanager --version` output (the styled `version` subcommand below
	// shows the same data with more context).
	rootCmd.SetVersionTemplate("passmanager {{ .Version }}\n")

	// Initialize storage
	var err error
	store, err = storage.NewStorage()
	if err != nil {
		ui.ErrorMsg("Error initializing storage: %v", err)
		os.Exit(1)
	}

	// Add commands (order shown in help: setup → daily use → destructive)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(viewCmd)
	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(versionCmd)
}
