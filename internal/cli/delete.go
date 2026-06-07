package cli

import (
	"fmt"

	"github.com/shoelfikar/password-manager/internal/crypto"
	"github.com/shoelfikar/password-manager/internal/ui"
	"github.com/shoelfikar/password-manager/pkg/utils"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:         "delete [credential-name]",
	Short:       "Delete a credential",
	Long:        `Delete a credential from the vault.`,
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

		// Check if credential exists
		if _, found := vault.FindByName(credentialName); !found {
			return fmt.Errorf("credential '%s' not found", credentialName)
		}

		// Confirm deletion
		confirmed, err := utils.Confirm(fmt.Sprintf("Are you sure you want to delete '%s'?", credentialName))
		if err != nil {
			return err
		}

		if !confirmed {
			ui.Info("Deletion cancelled.")
			return nil
		}

		// Delete credential
		if !vault.RemoveCredential(credentialName) {
			return fmt.Errorf("failed to delete credential")
		}

		// Save vault
		if err := store.SaveVault(vault, cryptoService); err != nil {
			return err
		}

		fmt.Println()
		ui.Success("Credential '%s' deleted successfully!", credentialName)

		return nil
	},
}
