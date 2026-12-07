package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"code.db.cafe/pauloo27/np/config"
	"github.com/spf13/cobra"
)

func newTmuxCmd() *cobra.Command {
	var (
		windowCountFlag    int
		windowsCommandFlag []string
	)

	tmuxCmd := &cobra.Command{
		Use:               "tmux [profile]",
		Short:             "Start a tmux session with nix develop shell",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: profileCompletion(true),
		Run: func(cmd *cobra.Command, args []string) {
			profilesPath := getProfilesPath()

			profile, ok := resolveProfile(args, profilesPath)
			if !ok {
				os.Exit(1)
			}

			cwd, err := os.Getwd()
			if err != nil {
				fmt.Fprintf(os.Stderr, "error getting current work directory: %v", err)
				os.Exit(1)
			}

			var projectTmux config.Tmux
			if project := workspace.Projects[cwd]; project != nil && project.Tmux != nil {
				projectTmux = *project.Tmux
			}

			sessionName := projectTmux.SessionName
			if sessionName == "" {
				sessionName = filepath.Base(cwd)
			}

			checkSession := exec.Command("tmux", "has-session", "-t", "="+sessionName)
			if checkSession.Run() == nil {
				tmuxAttach := []string{"tmux", "attach-session", "-t", "=" + sessionName}
				if err := runCommand(tmuxAttach...); err != nil {
					fmt.Fprintf(os.Stderr, "error attaching to tmux session: %v\n", err)
					os.Exit(1)
				}
				return
			}

			tmuxNewSession := []string{"tmux", "new-session", "-e", "SHOULD_USE_NIX_DEV=" + profile}
			var profileStartCmd string
			if profile != "none" {
				// One evaluation for all windows: parallel `nix develop` calls fight
				// over the store lock and copy the flake source once each.
				builtPath, ok := buildDevProfile(sessionName, profile, profilesPath)
				if !ok {
					os.Exit(1)
				}
				profileStartCmd = fmt.Sprintf("%s profile %s --built %s", os.Args[0], profile, builtPath)
				tmuxNewSession = append(tmuxNewSession, "-e", "NP_BUILT="+builtPath)
			}

			tmuxNewSession = append(tmuxNewSession, "-d", "-s", sessionName, "-c", cwd)
			if profileStartCmd != "" {
				tmuxNewSession = append(tmuxNewSession, profileStartCmd)
			}
			if err := runCommand(tmuxNewSession...); err != nil {
				fmt.Fprintf(os.Stderr, "error creating tmux session: %v\n", err)
				os.Exit(1)
			}

			windows := projectTmux.Windows
			if len(windows) == 0 || windowCountFlag > 0 || len(windowsCommandFlag) > 0 {
				windows = buildTmuxWindows(windowCountFlag, windowsCommandFlag)
			}

			for i, window := range windows {
				// First window already created by new-session, create the rest
				if i > 0 {
					tmuxNewWindow := []string{"tmux", "new-window", "-t", sessionName, "-c", cwd}
					if profileStartCmd != "" {
						tmuxNewWindow = append(tmuxNewWindow, profileStartCmd)
					}
					if err := runCommand(tmuxNewWindow...); err != nil {
						fmt.Fprintf(os.Stderr, "error creating additional window: %v\n", err)
					}
				}

				// Send command to window if it has one
				if window.Command != "" {
					windowIndex := cfg.TmuxBaseWindowIndex + i
					target := fmt.Sprintf("%s:%d", sessionName, windowIndex)
					tmuxSendKeys := []string{"tmux", "send-keys", "-t", target, window.Command, "Enter"}
					if err := runCommand(tmuxSendKeys...); err != nil {
						fmt.Fprintf(os.Stderr, "error sending command to window %d: %v\n", windowIndex, err)
					}
				}
			}

			windowSelection := []string{"tmux", "select-window", "-t", fmt.Sprintf("%s:%d", sessionName, cfg.TmuxBaseWindowIndex)}
			if err := runCommand(windowSelection...); err != nil {
				fmt.Fprintf(os.Stderr, "error selecting tmux window: %v\n", err)
				os.Exit(1)
			}

			tmuxAttach := []string{"tmux", "attach-session", "-t", sessionName}
			if err := runCommand(tmuxAttach...); err != nil {
				fmt.Fprintf(os.Stderr, "error attaching to tmux session: %v\n", err)
				os.Exit(1)
			}
		},
	}

	tmuxCmd.Flags().IntVarP(&windowCountFlag, "count", "c", 0, "Number of tmux windows to create")
	tmuxCmd.Flags().StringArrayVarP(&windowsCommandFlag, "window", "w", []string{}, "Add a window with a command")

	return tmuxCmd
}

func buildDevProfile(sessionName, profile, profilesPath string) (string, bool) {
	flakeRef, ok := resolveFlakeRef(profile, resolveVariation(), profilesPath)
	if !ok {
		return "", false
	}

	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error getting cache directory: %v\n", err)
		return "", false
	}

	profilesDir := filepath.Join(cacheDir, "np", "profiles")
	if err := os.MkdirAll(profilesDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "error creating profiles directory: %v\n", err)
		return "", false
	}

	builtPath := filepath.Join(profilesDir, sessionName)
	if err := runCommand("nix", "develop", flakeRef, "--profile", builtPath, "-c", "true"); err != nil {
		fmt.Fprintf(os.Stderr, "error building nix develop profile: %v\n", err)
		return "", false
	}

	// Each build adds a generation, and every generation is a GC root. Drop
	// the old ones so the GC can free shells that are no longer current.
	// Quiet on success: nix prints one line per removed generation.
	if out, err := exec.Command("nix", "profile", "wipe-history", "--profile", builtPath).CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not wipe old profile generations: %v\n%s", err, out)
	}

	return builtPath, true
}
