package cli

import (
	"fmt"
	"runtime"

	"github.com/shoelfikar/password-manager/internal/ui"
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version and build information",
	Long:  `Print the passmanager version, build commit, and Go runtime details.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println()
		ui.Info("passmanager %s", buildVersion)
		ui.Subtle("commit:   %s", buildSHA)
		ui.Subtle("go:       %s", runtime.Version())
		ui.Subtle("platform: %s/%s", runtime.GOOS, runtime.GOARCH)
		return nil
	},
}
