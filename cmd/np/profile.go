package main

import (
	"os"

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
			profilesPath := getProfilesPath()

			profile, ok := resolveProfile(args, profilesPath)
			if !ok {
				os.Exit(1)
			}

			flakeRef := builtProfile
			if flakeRef == "" {
				if variation == "" {
					variation = resolveVariation()
				}

				flakeRef, ok = resolveFlakeRef(profile, variation, profilesPath)
				if !ok {
					os.Exit(1)
				}
			}

			env := append(os.Environ(), "USING_NIX_DEV="+profile)
			execNix(env, "develop", flakeRef, "-c", getShell())
		},
	}

	cmd.Flags().StringVarP(&variation, "variation", "v", "", "Nix develop variation (e.g. node22)")
	cmd.Flags().StringVar(&builtProfile, "built", "", "Use a prebuilt nix develop profile instead of evaluating the flake")

	return cmd
}
