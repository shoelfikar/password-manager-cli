package cli

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yourusername/password-manager/internal/crypto"
	"github.com/yourusername/password-manager/pkg/utils"
)

var (
	searchShowPassword bool
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search for credentials",
	Long:  `Search for credentials by name, username, or URL.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if !store.VaultExists() {
			return fmt.Errorf("vault not found. Please run 'passmanager init' first")
		}

		query := args[0]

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

		// Search credentials
		results := vault.Search(query)

		if len(results) == 0 {
			fmt.Printf("\nNo credentials found matching '%s'\n", query)
			return nil
		}

		// Print header
		fmt.Println()
		fmt.Printf("Found %d credential(s) matching '%s':\n", len(results), query)
		fmt.Println(strings.Repeat("=", 80))
		fmt.Printf("%-3s | %-20s | %-25s | %-20s\n", "No", "Name", "Username", "Hint")
		fmt.Println(strings.Repeat("=", 80))

		// Print results
		for i, cred := range results {
			name := truncate(cred.Name, 20)
			username := truncate(cred.Username, 25)
			hint := truncate(cred.Hint, 20)

			fmt.Printf("%-3d | %-20s | %-25s | %-20s\n", i+1, name, username, hint)
		}

		fmt.Println(strings.Repeat("=", 80))

		// Ask if user wants to view a specific credential
		fmt.Println()
		viewCred, err := utils.Confirm("View a credential?")
		if err != nil {
			return err
		}

		if !viewCred {
			return nil
		}

		// Ask which credential to view
		input, err := utils.ReadInput("Enter credential number: ")
		if err != nil {
			return err
		}

		var selection int
		if _, err := fmt.Sscanf(input, "%d", &selection); err != nil {
			return fmt.Errorf("invalid selection")
		}

		if selection < 1 || selection > len(results) {
			return fmt.Errorf("invalid selection: must be between 1 and %d", len(results))
		}

		selectedCred := results[selection-1]

		// Decrypt password
		encryptedPassword, err := base64.StdEncoding.DecodeString(selectedCred.Password)
		if err != nil {
			return fmt.Errorf("failed to decode password: %w", err)
		}

		password, err := cryptoService.DecryptPassword(encryptedPassword)
		if err != nil {
			return fmt.Errorf("failed to decrypt password: %w", err)
		}

		// Mask password if not showing
		displayPassword := password
		if !searchShowPassword {
			displayPassword = maskPassword(password)
		}

		// Display credential details
		fmt.Println()
		fmt.Println("═══════════════════════════════════════════════════")
		fmt.Printf("Name:     %s\n", selectedCred.Name)
		fmt.Printf("Username: %s\n", selectedCred.Username)
		fmt.Printf("Password: %s\n", displayPassword)
		if !searchShowPassword {
			fmt.Println("          (use --show-password flag to reveal)")
		}
		if selectedCred.Hint != "" {
			fmt.Printf("Hint:     %s\n", selectedCred.Hint)
		}
		if selectedCred.URL != "" {
			fmt.Printf("URL:      %s\n", selectedCred.URL)
		}
		if selectedCred.Notes != "" {
			fmt.Printf("Notes:    %s\n", selectedCred.Notes)
		}
		fmt.Println("═══════════════════════════════════════════════════")

		// Ask if user wants to copy to clipboard
		fmt.Println()
		copyToClipboard, err := utils.Confirm("Copy password to clipboard?")
		if err != nil {
			return err
		}

		if copyToClipboard {
			if err := utils.CopyPasswordToClipboard(password); err != nil {
				return fmt.Errorf("failed to copy to clipboard: %w", err)
			}
			fmt.Println("✓ Password copied to clipboard!")
		}

		return nil
	},
}

func init() {
	searchCmd.Flags().BoolVarP(&searchShowPassword, "show-password", "s", false, "Show password in plain text")
}
