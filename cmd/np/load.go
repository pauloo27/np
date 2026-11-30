package main

import (
	"fmt"
	"os"
	"syscall"

	"github.com/spf13/cobra"
)

func newLoadCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "load",
		Short: "Load the profile if it should be using one and isn't",
		Run: func(cmd *cobra.Command, args []string) {
			shouldUse := os.Getenv("SHOULD_USE_NIX_DEV")
			if shouldUse == "" || shouldUse == "none" || os.Getenv("USING_NIX_DEV") != "" {
				return
			}

			npPath, err := os.Executable()
			if err != nil {
				fmt.Fprintf(os.Stderr, "error finding np executable: %v\n", err)
				os.Exit(1)
			}

			execArgs := []string{npPath, "profile", shouldUse}
			if builtPath := os.Getenv("NP_BUILT"); builtPath != "" {
				execArgs = append(execArgs, "--built", builtPath)
			}
			if err := syscall.Exec(npPath, execArgs, os.Environ()); err != nil {
				panic(err)
			}
		},
	}
}
