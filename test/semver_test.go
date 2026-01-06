package test

import (
	"strings"
	"testing"

	"github.com/example/semver-bump/internal"
)

func TestDetermineBumpType(t *testing.T) {
	tests := []struct {
		name    string
		commits []string
		want    string
	}{
		{"breaking change", []string{"feat!: new api"}, "major"},
		{"feature", []string{"feat: add feature"}, "minor"},
		{"fix", []string{"fix: bug fix"}, "patch"},
		{"mixed", []string{"feat: feature", "fix: bug"}, "minor"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := internal.DetermineBumpType(tt.commits, "")
			if err != nil {
				t.Errorf("DetermineBumpType() error = %v", err)
				return
			}
			if got != tt.want {
				t.Errorf("DetermineBumpType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidatePattern(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		wantErr bool
	}{
		{"valid pattern", "^feat:", false},
		{"empty pattern", "", false},
		{"too long", strings.Repeat("a", 501), true},
		{"too complex", "(a+)+(b+)+(c+)+(d+)+(e+)+(f+)+(g+)+(h+)+(i+)+(j+)+(k+)+", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := internal.ValidatePattern(tt.pattern)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePattern() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCalculateNextVersion(t *testing.T) {
	tests := []struct {
		name     string
		current  string
		bumpType string
		want     string
	}{
		{"patch bump", "1.2.3", "patch", "1.2.4"},
		{"minor bump", "1.2.3", "minor", "1.3.0"},
		{"major bump", "1.2.3", "major", "2.0.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := internal.CalculateNextVersion(tt.current, tt.bumpType)
			if err != nil {
				t.Errorf("CalculateNextVersion() error = %v", err)
				return
			}
			if got != tt.want {
				t.Errorf("CalculateNextVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}
