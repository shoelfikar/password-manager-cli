package cli

import (
	"fmt"

	"github.com/shoelfikar/password-manager/internal/crypto"
	"github.com/shoelfikar/password-manager/internal/ui"
	"github.com/shoelfikar/password-manager/pkg/utils"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all credentials",
	Long: `List all stored credentials (name and username only).

Reads the plaintext index, so it does NOT require the master password.
Passwords and hints are never shown here — use 'passmanager view <name>' for
full details.`,
	Annotations: map[string]string{"requiresVault": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		// Legacy vaults created before the index existed need a one-time build,
		// which requires the master password just this once.
		if !store.IndexExists() {
			if err := buildIndexFromVault(); err != nil {
				return err
			}
		}

		entries, err := store.LoadIndex()
		if err != nil {
			return err
		}

		if len(entries) == 0 {
			fmt.Println()
			ui.Info("No credentials stored yet.")
			ui.Subtle("Add one with: passmanager add")
			return nil
		}

		// Build table rows (no password, no hint).
		rows := make([][]string, 0, len(entries))
		for i, e := range entries {
			rows = append(rows, []string{
				fmt.Sprintf("%d", i+1),
				ui.Truncate(e.Name, 25),
				ui.Truncate(e.Username, 30),
			})
		}

		fmt.Println()
		fmt.Println(ui.CredentialsTable([]string{"No", "Name", "Username"}, rows))
		ui.Success("Total: %d credential(s)", len(entries))

		return nil
	},
}

// buildIndexFromVault decrypts the vault once (prompting for the master password)
// and writes the plaintext index, migrating vaults created before it existed.
func buildIndexFromVault() error {
	masterPassword, err := utils.ReadPassword("Enter master password (one-time, to build the list index): ")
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

	config, err := store.LoadConfig()
	if err != nil {
		return err
	}

	cryptoService := crypto.NewService(masterPassword, config.VaultSalt)
	vault, err := store.LoadVault(cryptoService)
	if err != nil {
		return err
	}

	return store.SaveIndex(vault)
}
