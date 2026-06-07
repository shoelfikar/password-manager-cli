package cli

import (
	"encoding/base64"
	"fmt"

	"github.com/shoelfikar/password-manager/internal/crypto"
	"github.com/shoelfikar/password-manager/internal/models"
	"github.com/shoelfikar/password-manager/internal/ui"
	"github.com/shoelfikar/password-manager/pkg/utils"
	"github.com/spf13/cobra"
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

// printCredentialDetail renders a credential inside a styled box. Shared by
// the view and search commands.
func printCredentialDetail(cred *models.Credential, password string, showPlain bool) {
	displayPassword := password
	if !showPlain {
		displayPassword = maskPassword(password) + "  " + ui.Hint("(use --show-password flag to reveal)")
	}

	fields := [][2]string{
		{"Name", cred.Name},
		{"Username", cred.Username},
		{"Password", displayPassword},
	}
	if cred.Hint != "" {
		fields = append(fields, [2]string{"Hint", cred.Hint})
	}
	if cred.URL != "" {
		fields = append(fields, [2]string{"URL", cred.URL})
	}
	if cred.Notes != "" {
		fields = append(fields, [2]string{"Notes", cred.Notes})
	}
	fields = append(fields,
		[2]string{"Created", cred.CreatedAt.Format("2006-01-02 15:04:05")},
		[2]string{"Updated", cred.UpdatedAt.Format("2006-01-02 15:04:05")},
	)

	fmt.Println(ui.CredentialDetail(fields))
}

var viewCmd = &cobra.Command{
	Use:   "view [credential-name]",
	Short: "View a credential's password",
	Long: `View the full details of a single credential, including its password.

Requires one argument: the exact credential name (the "Name" column shown by
'passmanager list'). You will be prompted for the master password. Add the
--show-password flag to reveal the password in plain text.`,
	Example: `  passmanager view Gmail
  passmanager view GitHub --show-password`,
	Args:        cobra.ExactArgs(1),
	Annotations: map[string]string{"requiresVault": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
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

		// Display credential details
		fmt.Println()
		printCredentialDetail(cred, password, showPassword)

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
	viewCmd.Flags().BoolVarP(&showPassword, "show-password", "s", false, "Show password in plain text")
}
