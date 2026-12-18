// Command aitk is the continuity and quality layer for AI coding agents.
package main

import (
	"os"

	"github.com/innaka-tech/ai-toolkit/v2/internal/cli"
	"github.com/innaka-tech/ai-toolkit/v2/internal/plugin"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "__reference" {
		os.Stdout.WriteString(cli.Reference())
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "__plugin" { // run from the repository root
		if err := plugin.Write("."); err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			os.Exit(1)
		}
		return
	}
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
