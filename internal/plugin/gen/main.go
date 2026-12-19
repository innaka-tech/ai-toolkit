// Command gen writes the Claude Code plugin files (.claude-plugin/, plugins/aitk/) from the
// embedded commands and skill. Run from the repository root: go run ./internal/plugin/gen
// It is a separate program so the release binary does not carry it.
package main

import (
	"os"

	"github.com/innaka-tech/ai-toolkit/v2/internal/plugin"
)

func main() {
	if _, err := os.Stat("cmd/aitk"); err != nil {
		os.Stderr.WriteString("run from the ai-toolkit repository root\n")
		os.Exit(1)
	}
	if err := plugin.Write("."); err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}
