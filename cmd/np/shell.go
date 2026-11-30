package main

import (
	"os"

	"github.com/spf13/cobra"
)

func newShellCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "shell [packages...]",
		Short: "Run nix shell with packages from nixpkgs",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			nixArgs := []string{"shell"}
			for _, pkg := range args {
				nixArgs = append(nixArgs, "nixpkgs#"+pkg)
			}
			nixArgs = append(nixArgs, "-c", getShell())

			execNix(os.Environ(), nixArgs...)
		},
	}
}
