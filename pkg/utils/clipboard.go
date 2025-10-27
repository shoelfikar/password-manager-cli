package utils

import (
	"fmt"

	"github.com/atotto/clipboard"
)

// CopyToClipboard copies text to the system clipboard
func CopyToClipboard(text string) error {
	return clipboard.WriteAll(text)
}

// GetFromClipboard gets text from the system clipboard
func GetFromClipboard() (string, error) {
	return clipboard.ReadAll()
}

// CopyPasswordToClipboard copies password to clipboard with a message
func CopyPasswordToClipboard(password string) error {
	if err := CopyToClipboard(password); err != nil {
		return fmt.Errorf("failed to copy to clipboard: %w", err)
	}
	return nil
}
