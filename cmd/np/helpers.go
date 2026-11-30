package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"code.db.cafe/pauloo27/np/config"
	"github.com/spf13/cobra"
)

func getProfilesPath() string {
	if cfg.ProfilesPath != "" {
		return cfg.ProfilesPath
	}

	configDir := config.GetConfigDir()
	if configDir == "" {
		return ""
	}
	return filepath.Join(configDir, "nix-conf/dev")
}

func profileCompletion(includeLocal bool) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		profilesPath := getProfilesPath()
		profiles, err := getAvailableProfiles(profilesPath)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		if includeLocal {
			profiles = append([]string{"none", "local"}, profiles...)
		}
		return profiles, cobra.ShellCompDirectiveNoFileComp
	}
}

func listAvailableProfiles(profilesPath string) {
	availableProfiles, err := getAvailableProfiles(profilesPath)
	if err == nil && len(availableProfiles) > 0 {
		fmt.Fprintf(os.Stderr, "available profiles: %s\n", strings.Join(availableProfiles, " "))
	}
}

func determineProfileName() (string, bool) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", false
	}

	if project, exists := workspace.Projects[cwd]; exists {
		return project.Profile, true
	}

	if _, err := os.Stat("flake.nix"); err == nil {
		return "local", true
	}

	// TODO: recursive check?

	return "", false
}

func getAvailableProfiles(profilesPath string) ([]string, error) {
	entries, err := os.ReadDir(profilesPath)
	if err != nil {
		return nil, err
	}

	var profiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			profiles = append(profiles, entry.Name())
		}
	}
	return profiles, nil
}

func runCommand(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func execNix(env []string, args ...string) {
	nixPath, err := exec.LookPath("nix")
	if err != nil {
		fmt.Fprintf(os.Stderr, "nix binary not found in PATH: %v\n", err)
		os.Exit(1)
	}
	if err := syscall.Exec(nixPath, append([]string{"nix"}, args...), env); err != nil {
		panic(err)
	}
}

func getShell() string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	return shell
}

func resolveVariation() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	if project, exists := workspace.Projects[cwd]; exists {
		return project.Variation
	}
	return ""
}

func resolveProfile(args []string, nixDevProfilesPath string) (string, bool) {
	if len(args) > 0 {
		return args[0], true
	}

	if envProfile := os.Getenv("USING_NIX_DEV"); envProfile != "" {
		return envProfile, true
	}

	if detectedProfile, found := determineProfileName(); found {
		return detectedProfile, true
	}

	fmt.Fprintf(os.Stderr, "no profile specified and could not determine one automatically\n")
	fmt.Fprintf(os.Stderr, "use 'np set <profile>' to set a profile for this directory\n")
	listAvailableProfiles(nixDevProfilesPath)
	return "", false
}

// Profile names are directory names, so a "/" can only mean a path.
func isPathProfile(profile string) bool {
	return strings.Contains(profile, "/")
}

func resolveFlakeRef(profile, variation, profilesPath string) (string, bool) {
	flakeRef := "."
	if isPathProfile(profile) {
		flakeRef = profile
		if _, err := os.Stat(filepath.Join(flakeRef, "flake.nix")); err != nil {
			fmt.Fprintf(os.Stderr, "no flake.nix in '%s'\n", flakeRef)
			return "", false
		}
	} else if profile != "local" {
		flakeRef = filepath.Join(profilesPath, profile)
		if _, err := os.Stat(flakeRef); os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "profile '%s' not found\n", profile)
			listAvailableProfiles(profilesPath)
			return "", false
		}
	}

	if variation != "" {
		flakeRef += "#" + variation
	}
	return flakeRef, true
}

func parseMetaPairs(pairs []string) (map[string]string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}

	meta := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		key, value, found := strings.Cut(pair, "=")
		if !found || key == "" {
			return nil, fmt.Errorf("invalid metadata '%s', expected key=value", pair)
		}
		meta[key] = value
	}
	return meta, nil
}

func buildTmuxWindows(windowCount int, windowCommands []string) []*config.TmuxWindow {
	totalCount := windowCount + len(windowCommands)
	if totalCount == 0 {
		windowCount = 1
		totalCount = 1
	}

	windows := make([]*config.TmuxWindow, 0, totalCount)

	for _, cmd := range windowCommands {
		windows = append(windows, &config.TmuxWindow{Command: cmd})
	}

	for range windowCount {
		windows = append(windows, &config.TmuxWindow{})
	}

	return windows
}
