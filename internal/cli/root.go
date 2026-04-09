// Package cli wires together the cobra command tree for the imgant CLI.
package cli

import (
	"github.com/spf13/cobra"
)

// Version is injected at build time via -ldflags.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// NewRootCmd builds the root command tree.
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "imgant",
		Short: "ImgAnt command line client",
		Long: `imgant is the command line client for ImgAnt image hosting.

It is designed to be ergonomic for both humans and AI agents:
  - Single-purpose subcommands
  - --json output for scripting
  - X-API-Key auth, no OAuth dance`,
		SilenceUsage: true,
	}

	cmd.AddCommand(newConfigCmd())
	cmd.AddCommand(newUploadCmd())
	cmd.AddCommand(newVersionCmd())
	return cmd
}
