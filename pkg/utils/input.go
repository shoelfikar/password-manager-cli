package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/shoelfikar/password-manager/internal/ui"
)

// ReadPassword reads a password from stdin without echoing
func ReadPassword(prompt string) (string, error) {
	fmt.Print(ui.PromptLabel(prompt))
	bytePassword, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println() // New line after password input
	if err != nil {
		return "", err
	}
	return string(bytePassword), nil
}

// ReadPasswordWithConfirm reads a password twice for confirmation
func ReadPasswordWithConfirm(prompt string) (string, error) {
	password, err := ReadPassword(prompt)
	if err != nil {
		return "", err
	}

	confirm, err := ReadPassword("Confirm password: ")
	if err != nil {
		return "", err
	}

	if password != confirm {
		return "", fmt.Errorf("passwords do not match")
	}

	return password, nil
}

// ReadInput reads a line of input from stdin
func ReadInput(prompt string) (string, error) {
	fmt.Print(ui.PromptLabel(prompt))
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(input), nil
}

// ReadInputWithDefault reads input with a default value
func ReadInputWithDefault(prompt, defaultValue string) (string, error) {
	if defaultValue != "" {
		prompt = fmt.Sprintf("%s [%s]: ", prompt, defaultValue)
	} else {
		prompt = fmt.Sprintf("%s: ", prompt)
	}

	input, err := ReadInput(prompt)
	if err != nil {
		return "", err
	}

	if input == "" && defaultValue != "" {
		return defaultValue, nil
	}

	return input, nil
}

// Confirm asks for yes/no confirmation
func Confirm(prompt string) (bool, error) {
	input, err := ReadInput(fmt.Sprintf("%s (y/n): ", prompt))
	if err != nil {
		return false, err
	}

	input = strings.ToLower(strings.TrimSpace(input))
	return input == "y" || input == "yes", nil
}
