package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newUnsetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unset",
		Short: "Unset workspace for the current directory",
		Run: func(cmd *cobra.Command, args []string) {
			_, cwd := mustGetCurrentProject()

			delete(workspace.Projects, cwd)

			mustSaveWorkspace()
			fmt.Printf("Unset profile for %s\n", cwd)
		},
	}
}
