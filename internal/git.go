package internal

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var pathValidationRegex = regexp.MustCompile(`^[a-zA-Z0-9._/-]+$`)
var prefixValidationRegex = regexp.MustCompile(`^[a-zA-Z0-9/_-]*$`)

func ValidatePrefix(prefix string) error {
	if prefix == "" {
		return nil
	}
	if strings.HasPrefix(prefix, "-") {
		return fmt.Errorf("prefix cannot start with dash")
	}
	if strings.ContainsAny(prefix, ";|&$`\n\r") {
		return fmt.Errorf("prefix contains invalid characters")
	}
	if !prefixValidationRegex.MatchString(prefix) {
		return fmt.Errorf("prefix must contain only alphanumeric, slash, underscore, or dash")
	}
	return nil
}

func ValidatePath(path string) error {
	if path == "" {
		return nil
	}
	if strings.HasPrefix(path, "-") {
		return fmt.Errorf("path cannot start with dash")
	}
	if strings.ContainsAny(path, ";|&$`\n\r") {
		return fmt.Errorf("path contains shell metacharacters")
	}
	if !pathValidationRegex.MatchString(path) {
		return fmt.Errorf("path contains invalid characters")
	}
	cleanPath := filepath.Clean(path)
	if strings.HasPrefix(cleanPath, "..") {
		return fmt.Errorf("path cannot traverse directories")
	}
	return nil
}

func GetLatestTag(prefix string) (string, error) {
	pattern := prefix + "*"
	if prefix == "" {
		pattern = "v*"
	}

	cmd := exec.Command("git", "describe", "--tags", "--abbrev=0", "--match", pattern)
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "0.0.0", nil
	}

	tag := strings.TrimSpace(out.String())
	version := strings.TrimPrefix(tag, prefix)
	return version, nil
}

func GetCommitsSinceTag(prefix, pathFilter string, includeMerge bool) ([]string, error) {
	pattern := prefix + "*"
	if prefix == "" {
		pattern = "v*"
	}

	args := []string{"log", "--format=%s", "--no-decorate"}

	if !includeMerge {
		args = append(args, "--no-merges")
	}

	descCmd := exec.Command("git", "describe", "--tags", "--abbrev=0", "--match", pattern)
	var tagOut bytes.Buffer
	descCmd.Stdout = &tagOut

	if err := descCmd.Run(); err == nil {
		tag := strings.TrimSpace(tagOut.String())
		args = append(args, tag+"..HEAD")
	}

	if pathFilter != "" {
		args = append(args, "--", pathFilter)
	}

	cmd := exec.Command("git", args...)
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	commits := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(commits) == 1 && commits[0] == "" {
		return []string{}, nil
	}

	return commits, nil
}
