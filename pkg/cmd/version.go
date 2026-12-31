package cmd

import (
	"fmt"
	"os"

	"github.com/opcr-io/policy/pkg/version"
)

type VersionCmd struct {
	Json  bool `flag:"json" help:"output version info as JSON object"`
	NoArt bool `flag:"no-art" help:"suppress ASCII art output"`
}

func (c *VersionCmd) Run(g *Globals) error {
	vi := version.GetVersionInfo()
	if c.NoArt {
		vi.AsciiArt = ""
	}

	if c.Json {
		str, err := vi.JSONString()
		if err != nil {
			return err
		}

		fmt.Fprintf(os.Stdout, "%s\n", str)

		return nil
	}

	fmt.Fprintf(os.Stdout, "%s\n", vi.String())

	return nil
}
