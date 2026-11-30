package main

import (
	"fmt"
	"os"
	"syscall"

	"github.com/spf13/cobra"
)

func newProfileCmd() *cobra.Command {
	var variation, builtProfile string

	cmd := &cobra.Command{
		Use:               "profile [profile]",
		Short:             "Run nix develop shell with profile",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: profileCompletion(true),
		Run: func(cmd *cobra.Command, args []string) {
			shell := getShell()

			profilesPath := getProfilesPath()

			profile, useLocalFlake, ok := resolveProfile(args, profilesPath)
			if !ok {
				os.Exit(1)
			}

			flakeRef := builtProfile
			if flakeRef == "" {
				if variation == "" {
					variation = resolveVariation()
				}

				flakeRef, ok = resolveFlakeRef(profile, useLocalFlake, variation, profilesPath)
				if !ok {
					os.Exit(1)
				}
			}

			nixArgs := []string{"nix", "develop", flakeRef, "-c", shell}
			env := append(os.Environ(), fmt.Sprintf("USING_NIX_DEV=%s", profile))

			nixPath, err := getBinPath("nix")
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}

			if err := syscall.Exec(nixPath, nixArgs, env); err != nil {
				panic(err)
			}
		},
	}

	cmd.Flags().StringVarP(&variation, "variation", "v", "", "Nix develop variation (e.g. node22)")
	cmd.Flags().StringVar(&builtProfile, "built", "", "Use a prebuilt nix develop profile instead of evaluating the flake")

	return cmd
}
