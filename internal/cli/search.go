package cli

import (
	"encoding/base64"
	"fmt"

	"github.com/shoelfikar/password-manager/internal/crypto"
	"github.com/shoelfikar/password-manager/internal/ui"
	"github.com/shoelfikar/password-manager/pkg/utils"
	"github.com/spf13/cobra"
)

var (
	searchShowPassword bool
)

var searchCmd = &cobra.Command{
	Use:         "search [query]",
	Short:       "Search for credentials",
	Long:        `Search for credentials by name, username, or URL.`,
	Args:        cobra.ExactArgs(1),
	Annotations: map[string]string{"requiresVault": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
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
			fmt.Println()
			ui.Info("No credentials found matching '%s'", query)
			return nil
		}

		// Print header
		fmt.Println()
		ui.Success("Found %d credential(s) matching '%s':", len(results), query)
		rows := make([][]string, 0, len(results))
		for i, cred := range results {
			rows = append(rows, []string{
				fmt.Sprintf("%d", i+1),
				ui.Truncate(cred.Name, 20),
				ui.Truncate(cred.Username, 25),
				ui.Truncate(cred.Hint, 20),
			})
		}
		fmt.Println(ui.CredentialsTable([]string{"No", "Name", "Username", "Hint"}, rows))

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

		// Display credential details
		fmt.Println()
		printCredentialDetail(&selectedCred, password, searchShowPassword)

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
			ui.Success("Password copied to clipboard!")
		}

		return nil
	},
}

func init() {
	searchCmd.Flags().BoolVarP(&searchShowPassword, "show-password", "s", false, "Show password in plain text")
}
