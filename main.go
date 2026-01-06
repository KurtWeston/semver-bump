package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/example/semver-bump/internal"
	"github.com/spf13/cobra"
)

var (
	dryRun      bool
	format      string
	prefix      string
	pattern     string
	pathFilter  string
	includeMerge bool
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "semver-bump",
		Short: "Calculate next semantic version from conventional commits",
		RunE:  run,
	}

	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview version without creating tag")
	rootCmd.Flags().StringVar(&format, "format", "plain", "Output format: plain, json, export")
	rootCmd.Flags().StringVar(&prefix, "prefix", "", "Tag prefix for monorepo (e.g., 'api/')")
	rootCmd.Flags().StringVar(&pattern, "pattern", "", "Custom commit pattern regex")
	rootCmd.Flags().StringVar(&pathFilter, "path", "", "Filter commits by path")
	rootCmd.Flags().BoolVar(&includeMerge, "include-merge", false, "Include merge commits")

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) error {
	if err := internal.ValidatePrefix(prefix); err != nil {
		return fmt.Errorf("invalid prefix: %w", err)
	}

	if err := internal.ValidatePath(pathFilter); err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	currentVersion, err := internal.GetLatestTag(prefix)
	if err != nil {
		return fmt.Errorf("failed to get latest tag: %w", err)
	}

	commits, err := internal.GetCommitsSinceTag(prefix, pathFilter, includeMerge)
	if err != nil {
		return fmt.Errorf("failed to get commits: %w", err)
	}

	if len(commits) == 0 {
		return fmt.Errorf("no commits found since last tag")
	}

	bumpType, err := internal.DetermineBumpType(commits, pattern)
	if err != nil {
		return fmt.Errorf("failed to determine bump type: %w", err)
	}

	nextVersion, err := internal.CalculateNextVersion(currentVersion, bumpType)
	if err != nil {
		return fmt.Errorf("failed to calculate next version: %w", err)
	}

	switch format {
	case "json":
		data := map[string]string{
			"current": currentVersion,
			"next":    nextVersion,
			"bump":    bumpType,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(data); err != nil {
			return err
		}
	case "export":
		fmt.Printf("export CURRENT_VERSION=%s\n", currentVersion)
		fmt.Printf("export NEXT_VERSION=%s\n", nextVersion)
		fmt.Printf("export BUMP_TYPE=%s\n", bumpType)
	default:
		fmt.Println(nextVersion)
	}

	exitCode := map[string]int{"patch": 0, "minor": 1, "major": 2}[bumpType]
	os.Exit(exitCode)
	return nil
}
