package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yourusername/password-manager/internal/crypto"
	"github.com/yourusername/password-manager/pkg/utils"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all credentials",
	Long:  `List all stored credentials with their hints (passwords are hidden).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !store.VaultExists() {
			return fmt.Errorf("vault not found. Please run 'passmanager init' first")
		}

		// Verify master password
		masterPassword, err := utils.ReadPassword("Enter master password: ")
		if err != nil {
			return err
		}

		verified, err := store.VerifyMasterPassword(masterPassword)
		if err != nil {
			return err
		}
		if !verified {
			return fmt.Errorf("incorrect master password")
		}

		// Load config to get vault salt
		config, err := store.LoadConfig()
		if err != nil {
			return err
		}

		// Create crypto service with vault salt
		cryptoService := crypto.NewService(masterPassword, config.VaultSalt)

		// Load vault
		vault, err := store.LoadVault(cryptoService)
		if err != nil {
			return err
		}

		if len(vault.Credentials) == 0 {
			fmt.Println("\nNo credentials stored yet.")
			fmt.Println("Add one with: passmanager add")
			return nil
		}

		// Print header
		fmt.Println()
		fmt.Println(strings.Repeat("=", 80))
		fmt.Printf("%-3s | %-20s | %-25s | %-20s\n", "No", "Name", "Username", "Hint")
		fmt.Println(strings.Repeat("=", 80))

		// Print credentials
		for i, cred := range vault.Credentials {
			name := truncate(cred.Name, 20)
			username := truncate(cred.Username, 25)
			hint := truncate(cred.Hint, 20)

			fmt.Printf("%-3d | %-20s | %-25s | %-20s\n", i+1, name, username, hint)
		}

		fmt.Println(strings.Repeat("=", 80))
		fmt.Printf("\nTotal: %d credential(s)\n", len(vault.Credentials))

		return nil
	},
}

// truncate truncates a string to a maximum length
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
