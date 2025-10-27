package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yourusername/password-manager/internal/crypto"
	"github.com/yourusername/password-manager/pkg/utils"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [credential-name]",
	Short: "Delete a credential",
	Long:  `Delete a credential from the vault.`,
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
			fmt.Println("Deletion cancelled.")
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

		fmt.Printf("\n✓ Credential '%s' deleted successfully!\n", credentialName)

		return nil
	},
}
