package internal

import (
	"testing"
)

func TestValidatePrefix(t *testing.T) {
	tests := []struct {
		name    string
		prefix  string
		wantErr bool
	}{
		{"empty prefix", "", false},
		{"valid prefix", "api/", false},
		{"valid with dash", "api-v1/", false},
		{"starts with dash", "-api/", true},
		{"shell metachar semicolon", "api;", true},
		{"shell metachar pipe", "api|", true},
		{"invalid chars", "api@#$", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePrefix(tt.prefix)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePrefix() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"empty path", "", false},
		{"valid path", "src/main.go", false},
		{"valid with dots", "src/file.test.go", false},
		{"starts with dash", "-path", true},
		{"shell metachar", "path;rm", true},
		{"directory traversal", "../etc/passwd", true},
		{"invalid chars", "path@#", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePath(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePath() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetLatestTag(t *testing.T) {
	tests := []struct {
		name    string
		prefix  string
		wantErr bool
	}{
		{"no prefix", "", false},
		{"with prefix", "api/", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version, err := GetLatestTag(tt.prefix)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetLatestTag() error = %v, wantErr %v", err, tt.wantErr)
			}
			if version == "" {
				t.Error("GetLatestTag() returned empty version")
			}
		})
	}
}

func TestGetCommitsSinceTag(t *testing.T) {
	tests := []struct {
		name         string
		prefix       string
		pathFilter   string
		includeMerge bool
		wantErr      bool
	}{
		{"no filters", "", "", false, false},
		{"with path filter", "", "src/", false, false},
		{"include merge commits", "", "", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commits, err := GetCommitsSinceTag(tt.prefix, tt.pathFilter, tt.includeMerge)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetCommitsSinceTag() error = %v, wantErr %v", err, tt.wantErr)
			}
			if commits == nil {
				t.Error("GetCommitsSinceTag() returned nil")
			}
		})
	}
}