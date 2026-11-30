package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func newRunCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "run [package] [-- args...]",
		Short: "Run a package from nixpkgs",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			pkg := args[0]

			var nixArgs []string

			if alias, ok := cfg.Aliases[pkg]; ok {
				fmt.Fprintf(os.Stderr, "Resolved alias %s -> %s (%s)\n", pkg, alias.Package, alias.Command)
				nixArgs = []string{"shell", "nixpkgs#" + alias.Package, "--command", alias.Command}
				nixArgs = append(nixArgs, args[1:]...)
			} else {
				nixArgs = []string{"run", "nixpkgs#" + pkg}
				if len(args) > 1 {
					nixArgs = append(nixArgs, "--")
					nixArgs = append(nixArgs, args[1:]...)
				}
			}

			execNix(os.Environ(), nixArgs...)
		},
	}
}
