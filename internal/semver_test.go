package internal

import (
	"strings"
	"testing"
)

func TestValidatePattern(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		wantErr bool
	}{
		{"empty pattern", "", false},
		{"valid pattern", `^(feat|fix):`, false},
		{"too long", strings.Repeat("a", 501), true},
		{"too complex parens", strings.Repeat("(", 11), true},
		{"too complex stars", strings.Repeat("*", 11), true},
		{"invalid regex", "[", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePattern(tt.pattern)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePattern() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDetermineBumpType(t *testing.T) {
	tests := []struct {
		name    string
		commits []string
		pattern string
		want    string
		wantErr bool
	}{
		{
			"breaking change",
			[]string{"feat!: breaking change"},
			"",
			"major",
			false,
		},
		{
			"breaking with text",
			[]string{"feat: something\n\nBREAKING CHANGE: breaks api"},
			"",
			"major",
			false,
		},
		{
			"feature commit",
			[]string{"feat: add new feature"},
			"",
			"minor",
			false,
		},
		{
			"fix commit",
			[]string{"fix: bug fix"},
			"",
			"patch",
			false,
		},
		{
			"no conventional commits",
			[]string{"random commit"},
			"",
			"patch",
			false,
		},
		{
			"custom pattern",
			[]string{"FEAT: custom"},
			`^FEAT:`,
			"patch",
			false,
		},
		{
			"invalid pattern",
			[]string{"feat: test"},
			"[",
			"",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DetermineBumpType(tt.commits, tt.pattern)
			if (err != nil) != tt.wantErr {
				t.Errorf("DetermineBumpType() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("DetermineBumpType() = %v, want %v", got, tt.want)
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
		wantErr  bool
	}{
		{"patch bump", "1.2.3", "patch", "1.2.4", false},
		{"minor bump", "1.2.3", "minor", "1.3.0", false},
		{"major bump", "1.2.3", "major", "2.0.0", false},
		{"with v prefix", "v1.2.3", "patch", "1.2.4", false},
		{"invalid version", "invalid", "patch", "", true},
		{"invalid bump type", "1.2.3", "invalid", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateNextVersion(tt.current, tt.bumpType)
			if (err != nil) != tt.wantErr {
				t.Errorf("CalculateNextVersion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("CalculateNextVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}