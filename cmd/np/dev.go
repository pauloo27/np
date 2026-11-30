package main

import (
	"os"

	"github.com/spf13/cobra"
)

func newDevCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "dev",
		Short: "Run nix develop shell in current directory",
		Run: func(cmd *cobra.Command, args []string) {
			execNix(os.Environ(), "develop", "-c", getShell())
		},
	}
}
