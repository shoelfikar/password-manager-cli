package main

import (
	"github.com/shoelfikar/password-manager/internal/cli"
)

// Build metadata, injected at release time via GoReleaser ldflags
// (-X main.buildVersion / -X main.buildSHA). Defaults apply to local `go build`.
var (
	buildVersion = "dev"
	buildSHA     = "none"
)

func main() {
	cli.Execute(buildVersion, buildSHA)
}
