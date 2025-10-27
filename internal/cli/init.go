package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yourusername/password-manager/pkg/utils"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the password manager",
	Long:  `Initialize the password manager by creating a master password.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Check if vault already exists
		if store.VaultExists() {
			return fmt.Errorf("vault already exists at %s", store.GetVaultPath())
		}

		fmt.Println("Welcome to Password Manager!")
		fmt.Println("Please create a master password to encrypt your credentials.")
		fmt.Println()
		fmt.Println("IMPORTANT: Remember this password! It cannot be recovered if lost.")
		fmt.Println()

		// Read master password
		masterPassword, err := utils.ReadPasswordWithConfirm("Enter master password: ")
		if err != nil {
			return fmt.Errorf("failed to read password: %w", err)
		}

		if len(masterPassword) < 8 {
			return fmt.Errorf("master password must be at least 8 characters long")
		}

		// Initialize storage
		if err := store.Initialize(masterPassword); err != nil {
			return fmt.Errorf("failed to initialize vault: %w", err)
		}

		fmt.Println()
		fmt.Println("✓ Password manager initialized successfully!")
		fmt.Printf("Vault created at: %s\n", store.GetVaultPath())
		fmt.Println()
		fmt.Println("You can now add credentials with: passmanager add")

		return nil
	},
}
