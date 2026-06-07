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
	addName     string
	addUsername string
	addPassword string
	addHint     string
	addURL      string
	addNotes    string
)

var addCmd = &cobra.Command{
	Use:         "add",
	Short:       "Add a new credential",
	Long:        `Add a new credential to the vault with encrypted password.`,
	Annotations: map[string]string{"requiresVault": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		var err error

		// Interactive mode if flags not provided
		if addName == "" {
			addName, err = utils.ReadInput("Enter credential name (e.g., Gmail, GitHub): ")
			if err != nil {
				return err
			}
		}

		if addUsername == "" {
			addUsername, err = utils.ReadInput("Enter username/email: ")
			if err != nil {
				return err
			}
		}

		if addPassword == "" {
			addPassword, err = utils.ReadPassword("Enter password: ")
			if err != nil {
				return err
			}
		}

		if addHint == "" {
			addHint, err = utils.ReadInputWithDefault("Enter password hint (optional)", "")
			if err != nil {
				return err
			}
		}

		if addURL == "" {
			addURL, err = utils.ReadInputWithDefault("Enter URL (optional)", "")
			if err != nil {
				return err
			}
		}

		if addNotes == "" {
			addNotes, err = utils.ReadInputWithDefault("Enter notes (optional)", "")
			if err != nil {
				return err
			}
		}

		// Verify master password
		masterPassword, err := utils.ReadPassword("\nEnter master password: ")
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

		// Create crypto service with vault salt (not master password salt!)
		cryptoService := crypto.NewService(masterPassword, config.VaultSalt)

		// Load vault
		vault, err := store.LoadVault(cryptoService)
		if err != nil {
			return err
		}

		// Check if credential with same name exists
		if _, exists := vault.FindByName(addName); exists {
			return fmt.Errorf("credential with name '%s' already exists", addName)
		}

		// Encrypt password
		encryptedPassword, err := cryptoService.EncryptPassword(addPassword)
		if err != nil {
			return err
		}

		// Create credential (store password as base64 encoded encrypted bytes)
		cred := models.NewCredential(
			addName,
			addUsername,
			base64.StdEncoding.EncodeToString(encryptedPassword),
			addHint,
			addURL,
			addNotes,
		)

		// Add to vault
		vault.AddCredential(cred)

		// Save vault
		if err := store.SaveVault(vault, cryptoService); err != nil {
			return err
		}

		fmt.Println()
		ui.Success("Credential '%s' added successfully!", addName)

		return nil
	},
}

func init() {
	addCmd.Flags().StringVarP(&addName, "name", "n", "", "Credential name")
	addCmd.Flags().StringVarP(&addUsername, "username", "u", "", "Username or email")
	addCmd.Flags().StringVarP(&addPassword, "password", "p", "", "Password")
	addCmd.Flags().StringVar(&addHint, "hint", "", "Password hint")
	addCmd.Flags().StringVar(&addURL, "url", "", "Website URL")
	addCmd.Flags().StringVar(&addNotes, "notes", "", "Additional notes")
}
