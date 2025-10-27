package cli

import (
	"encoding/base64"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yourusername/password-manager/internal/crypto"
	"github.com/yourusername/password-manager/pkg/utils"
)

var (
	updateUsername string
	updatePassword string
	updateHint     string
	updateURL      string
	updateNotes    string
)

var updateCmd = &cobra.Command{
	Use:   "update [credential-name]",
	Short: "Update a credential",
	Long:  `Update an existing credential's details.`,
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

		fmt.Printf("\nUpdating credential: %s\n", credentialName)
		fmt.Println("Press Enter to keep current value, or type new value:")
		fmt.Println()

		// Update username if provided or prompt
		if updateUsername == "" {
			updateUsername, err = utils.ReadInputWithDefault("Username", cred.Username)
			if err != nil {
				return err
			}
		}
		cred.Username = updateUsername

		// Update password if provided or prompt
		if updatePassword == "" {
			changePassword, err := utils.Confirm("Change password?")
			if err != nil {
				return err
			}
			if changePassword {
				updatePassword, err = utils.ReadPassword("Enter new password: ")
				if err != nil {
					return err
				}
			}
		}

		if updatePassword != "" {
			// Encrypt new password
			encryptedPassword, err := cryptoService.EncryptPassword(updatePassword)
			if err != nil {
				return err
			}
			cred.Password = base64.StdEncoding.EncodeToString(encryptedPassword)
		}

		// Update hint if provided or prompt
		if updateHint == "" {
			updateHint, err = utils.ReadInputWithDefault("Hint", cred.Hint)
			if err != nil {
				return err
			}
		}
		cred.Hint = updateHint

		// Update URL if provided or prompt
		if updateURL == "" {
			updateURL, err = utils.ReadInputWithDefault("URL", cred.URL)
			if err != nil {
				return err
			}
		}
		cred.URL = updateURL

		// Update notes if provided or prompt
		if updateNotes == "" {
			updateNotes, err = utils.ReadInputWithDefault("Notes", cred.Notes)
			if err != nil {
				return err
			}
		}
		cred.Notes = updateNotes

		// Update timestamp
		cred.Update()

		// Save vault
		if err := store.SaveVault(vault, cryptoService); err != nil {
			return err
		}

		fmt.Printf("\n✓ Credential '%s' updated successfully!\n", credentialName)

		return nil
	},
}

func init() {
	updateCmd.Flags().StringVarP(&updateUsername, "username", "u", "", "New username")
	updateCmd.Flags().StringVarP(&updatePassword, "password", "p", "", "New password")
	updateCmd.Flags().StringVar(&updateHint, "hint", "", "New password hint")
	updateCmd.Flags().StringVar(&updateURL, "url", "", "New URL")
	updateCmd.Flags().StringVar(&updateNotes, "notes", "", "New notes")
}
