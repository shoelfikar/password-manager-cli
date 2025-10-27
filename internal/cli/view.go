package cli

import (
	"encoding/base64"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yourusername/password-manager/internal/crypto"
	"github.com/yourusername/password-manager/pkg/utils"
)

var (
	showPassword bool
)

// maskPassword masks a password with asterisks
func maskPassword(password string) string {
	if len(password) == 0 {
		return ""
	}
	// Show length of password with asterisks
	masked := ""
	for i := 0; i < len(password); i++ {
		masked += "*"
	}
	return masked
}

var viewCmd = &cobra.Command{
	Use:   "view [credential-name]",
	Short: "View a credential's password",
	Long:  `View a credential's password. You will be prompted for the master password. Use --show-password flag to reveal the password.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if !store.VaultExists() {
			return fmt.Errorf("vault not found. Please run 'passmanager init' first")
		}

		credentialName := args[0]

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

		// Find credential
		cred, found := vault.FindByName(credentialName)
		if !found {
			return fmt.Errorf("credential '%s' not found", credentialName)
		}

		// Decrypt password
		encryptedPassword, err := base64.StdEncoding.DecodeString(cred.Password)
		if err != nil {
			return fmt.Errorf("failed to decode password: %w", err)
		}

		password, err := cryptoService.DecryptPassword(encryptedPassword)
		if err != nil {
			return fmt.Errorf("failed to decrypt password: %w", err)
		}

		// Mask password if not showing
		displayPassword := password
		if !showPassword {
			displayPassword = maskPassword(password)
		}

		// Display credential details
		fmt.Println()
		fmt.Println("═══════════════════════════════════════════════════")
		fmt.Printf("Name:     %s\n", cred.Name)
		fmt.Printf("Username: %s\n", cred.Username)
		fmt.Printf("Password: %s\n", displayPassword)
		if !showPassword {
			fmt.Println("          (use --show-password flag to reveal)")
		}
		if cred.Hint != "" {
			fmt.Printf("Hint:     %s\n", cred.Hint)
		}
		if cred.URL != "" {
			fmt.Printf("URL:      %s\n", cred.URL)
		}
		if cred.Notes != "" {
			fmt.Printf("Notes:    %s\n", cred.Notes)
		}
		fmt.Printf("Created:  %s\n", cred.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("Updated:  %s\n", cred.UpdatedAt.Format("2006-01-02 15:04:05"))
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
	viewCmd.Flags().BoolVarP(&showPassword, "show-password", "s", false, "Show password in plain text")
}
