package internal

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
)

var defaultPattern = regexp.MustCompile(`^(feat|fix|docs|style|refactor|perf|test|chore)(\(.+\))?!?:\s`)
var breakingPattern = regexp.MustCompile(`BREAKING[- ]CHANGE:`)

func ValidatePattern(pattern string) error {
	if pattern == "" {
		return nil
	}
	if len(pattern) > 500 {
		return fmt.Errorf("pattern too long (max 500 characters)")
	}
	if strings.Count(pattern, "(") > 10 || strings.Count(pattern, "*") > 10 {
		return fmt.Errorf("pattern too complex")
	}
	_, err := regexp.Compile(pattern)
	return err
}

func matchWithTimeout(re *regexp.Regexp, text string, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	resultCh := make(chan bool, 1)
	go func() {
		resultCh <- re.MatchString(text)
	}()

	select {
	case result := <-resultCh:
		return result
	case <-ctx.Done():
		return false
	}
}

func DetermineBumpType(commits []string, customPattern string) (string, error) {
	if err := ValidatePattern(customPattern); err != nil {
		return "", fmt.Errorf("invalid pattern: %w", err)
	}

	var pattern *regexp.Regexp
	if customPattern != "" {
		pattern = regexp.MustCompile(customPattern)
	} else {
		pattern = defaultPattern
	}

	hasMajor := false
	hasMinor := false
	hasPatch := false

	for _, commit := range commits {
		if breakingPattern.MatchString(commit) || strings.Contains(commit, "!") {
			hasMajor = true
			break
		}

		if !matchWithTimeout(pattern, commit, 100*time.Millisecond) {
			continue
		}

		if strings.HasPrefix(commit, "feat") {
			hasMinor = true
		} else if strings.HasPrefix(commit, "fix") {
			hasPatch = true
		}
	}

	if hasMajor {
		return "major", nil
	}
	if hasMinor {
		return "minor", nil
	}
	if hasPatch {
		return "patch", nil
	}
	return "patch", nil
}

func CalculateNextVersion(current, bumpType string) (string, error) {
	current = strings.TrimPrefix(current, "v")

	v, err := semver.NewVersion(current)
	if err != nil {
		return "", fmt.Errorf("invalid current version: %w", err)
	}

	var next semver.Version
	switch bumpType {
	case "major":
		next = v.IncMajor()
	case "minor":
		next = v.IncMinor()
	case "patch":
		next = v.IncPatch()
	default:
		return "", fmt.Errorf("invalid bump type: %s", bumpType)
	}

	return next.String(), nil
}
