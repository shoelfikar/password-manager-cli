// Package ui centralizes terminal styling for the CLI so every command renders
// consistently. It wraps charmbracelet/lipgloss, which auto-detects non-TTY
// output and the NO_COLOR env var, so piped/redirected output stays clean.
package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

// Color palette (ANSI 256 codes work across most terminals).
var (
	colorSuccess = lipgloss.Color("42")  // green
	colorError   = lipgloss.Color("196") // red
	colorWarn    = lipgloss.Color("214") // orange/yellow
	colorInfo    = lipgloss.Color("39")  // cyan/blue
	colorAccent  = lipgloss.Color("212") // pink/magenta accent
	colorSubtle  = lipgloss.Color("244") // grey
	colorBorder  = lipgloss.Color("63")  // muted purple-blue
)

// Reusable styles.
var (
	successStyle = lipgloss.NewStyle().Foreground(colorSuccess).Bold(true)
	errorStyle   = lipgloss.NewStyle().Foreground(colorError).Bold(true)
	warnStyle    = lipgloss.NewStyle().Foreground(colorWarn)
	infoStyle    = lipgloss.NewStyle().Foreground(colorInfo)
	subtleStyle  = lipgloss.NewStyle().Foreground(colorSubtle)
	labelStyle   = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	promptStyle  = lipgloss.NewStyle().Foreground(colorInfo)
	headingStyle = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	cmdNameStyle = lipgloss.NewStyle().Foreground(colorInfo).Bold(true)
	usageStyle   = lipgloss.NewStyle().Foreground(colorSuccess)

	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("230")).
			Background(colorAccent).
			Bold(true).
			Padding(0, 1)
)

// Title prints a prominent heading.
func Title(text string) {
	fmt.Println(titleStyle.Render(text))
}

// HelpSection is one labeled group of name/description rows in the help view.
type HelpSection struct {
	Heading string
	Items   [][2]string // {name, description}
}

// HelpView renders a styled help screen: a banner title, description, usage,
// command sections with aligned colored names, flags, and a footer hint.
func HelpView(title, description, usage, example string, sections []HelpSection, flags, footer string) string {
	var b strings.Builder

	b.WriteString(titleStyle.Render(title))
	b.WriteString("\n")

	if description != "" {
		b.WriteString("\n" + subtleStyle.Render(description) + "\n")
	}

	if usage != "" {
		b.WriteString("\n" + headingStyle.Render("USAGE") + "\n")
		b.WriteString("  " + usageStyle.Render(usage) + "\n")
	}

	if example != "" {
		b.WriteString("\n" + headingStyle.Render("EXAMPLE") + "\n")
		b.WriteString(usageStyle.Render(strings.TrimRight(example, "\n")) + "\n")
	}

	// Align command names across every section.
	nameWidth := 0
	for _, s := range sections {
		for _, it := range s.Items {
			if len(it[0]) > nameWidth {
				nameWidth = len(it[0])
			}
		}
	}

	for _, s := range sections {
		if len(s.Items) == 0 {
			continue
		}
		b.WriteString("\n" + headingStyle.Render(s.Heading) + "\n")
		for _, it := range s.Items {
			name := cmdNameStyle.Render(fmt.Sprintf("%-*s", nameWidth, it[0]))
			b.WriteString("  " + name + "  " + subtleStyle.Render(it[1]) + "\n")
		}
	}

	if flags != "" {
		b.WriteString("\n" + headingStyle.Render("FLAGS") + "\n")
		b.WriteString(strings.TrimRight(flags, "\n") + "\n")
	}

	if footer != "" {
		b.WriteString("\n" + subtleStyle.Render(footer) + "\n")
	}

	return b.String()
}

// Success prints a green ✓-prefixed message to stdout.
func Success(format string, args ...any) {
	fmt.Println(successStyle.Render("✓ " + fmt.Sprintf(format, args...)))
}

// Info prints an informational (cyan) message to stdout.
func Info(format string, args ...any) {
	fmt.Println(infoStyle.Render(fmt.Sprintf(format, args...)))
}

// Warn prints a warning (orange) message to stdout.
func Warn(format string, args ...any) {
	fmt.Println(warnStyle.Render(fmt.Sprintf(format, args...)))
}

// Subtle prints a muted/secondary message to stdout.
func Subtle(format string, args ...any) {
	fmt.Println(subtleStyle.Render(fmt.Sprintf(format, args...)))
}

// Error prints a red ✗-prefixed error to stderr.
func Error(err error) {
	fmt.Fprintln(os.Stderr, errorStyle.Render("✗ "+err.Error()))
}

// ErrorMsg prints a red ✗-prefixed formatted error to stderr.
func ErrorMsg(format string, args ...any) {
	fmt.Fprintln(os.Stderr, errorStyle.Render("✗ "+fmt.Sprintf(format, args...)))
}

// PromptLabel styles an input prompt label used by pkg/utils.
func PromptLabel(text string) string {
	return promptStyle.Render(text)
}

// CredentialsTable renders rows as a rounded, colored table.
func CredentialsTable(headers []string, rows [][]string) string {
	return table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(colorBorder)).
		Headers(headers...).
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return labelStyle.Padding(0, 1)
			}
			return lipgloss.NewStyle().Padding(0, 1)
		}).
		Render()
}

// CredentialDetail renders label/value pairs inside a rounded box.
func CredentialDetail(fields [][2]string) string {
	var b strings.Builder
	maxLabel := 0
	for _, f := range fields {
		if len(f[0]) > maxLabel {
			maxLabel = len(f[0])
		}
	}
	for i, f := range fields {
		if i > 0 {
			b.WriteString("\n")
		}
		label := labelStyle.Render(fmt.Sprintf("%-*s", maxLabel, f[0]))
		b.WriteString(label + "  " + f[1])
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(0, 1)
	return box.Render(b.String())
}

// Hint styles secondary hint text (e.g. "(use --show-password flag to reveal)").
func Hint(text string) string {
	return subtleStyle.Render(text)
}

// Truncate shortens a string to maxLen, appending "..." when cut.
func Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
