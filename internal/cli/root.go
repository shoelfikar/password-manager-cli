package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/yourusername/password-manager/internal/storage"
)

var (
	store *storage.Storage
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "passmanager",
	Short: "A secure password manager CLI",
	Long: `Password Manager is a secure CLI tool for managing your credentials.
All passwords are encrypted with AES-256-GCM encryption.`,
}

// Execute executes the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Initialize storage
	var err error
	store, err = storage.NewStorage()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing storage: %v\n", err)
		os.Exit(1)
	}

	// Add commands
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(viewCmd)
	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(updateCmd)
}
