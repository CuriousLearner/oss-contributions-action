package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	content := `
username: "testuser"
include:
  repos:
    - "owner/repo1"
  orgs:
    - "myorg"
exclude:
  repos:
    - "owner/excluded"
  orgs:
    - "excludedorg"
repo_overrides:
  owner/repo1:
    display_name: "My Repo"
    description: "A cool repo"
output:
  file: "README.md"
  heading: "## My Contributions"
`
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, ".contributions.yml")
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.Username != "testuser" {
		t.Errorf("expected username 'testuser', got %q", cfg.Username)
	}

	if cfg.Output.Heading != "## My Contributions" {
		t.Errorf("expected heading '## My Contributions', got %q", cfg.Output.Heading)
	}

	// Check defaults were applied.
	if cfg.Output.StartMarker != "<!-- OSS_CONTRIBUTIONS_START -->" {
		t.Errorf("expected default start marker, got %q", cfg.Output.StartMarker)
	}
}

func TestLoadConfigMissingUsername(t *testing.T) {
	content := `
output:
  file: "README.md"
`
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, ".contributions.yml")
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(cfgPath)
	if err == nil {
		t.Fatal("expected error for missing username, got nil")
	}
}

func TestIsRepoIncluded(t *testing.T) {
	tests := []struct {
		name     string
		cfg      Config
		owner    string
		repo     string
		expected bool
	}{
		{
			name:     "no filters includes everything",
			cfg:      Config{Username: "u"},
			owner:    "any",
			repo:     "repo",
			expected: true,
		},
		{
			name: "excluded repo",
			cfg: Config{
				Username: "u",
				Exclude:  &ExcludeFilter{Repos: []string{"bad/repo"}},
			},
			owner:    "bad",
			repo:     "repo",
			expected: false,
		},
		{
			name: "excluded org",
			cfg: Config{
				Username: "u",
				Exclude:  &ExcludeFilter{Orgs: []string{"badorg"}},
			},
			owner:    "badorg",
			repo:     "anything",
			expected: false,
		},
		{
			name: "include repo match",
			cfg: Config{
				Username: "u",
				Include:  &IncludeFilter{Repos: []string{"good/repo"}},
			},
			owner:    "good",
			repo:     "repo",
			expected: true,
		},
		{
			name: "include repo no match",
			cfg: Config{
				Username: "u",
				Include:  &IncludeFilter{Repos: []string{"good/repo"}},
			},
			owner:    "other",
			repo:     "repo",
			expected: false,
		},
		{
			name: "include org match",
			cfg: Config{
				Username: "u",
				Include:  &IncludeFilter{Orgs: []string{"myorg"}},
			},
			owner:    "myorg",
			repo:     "anything",
			expected: true,
		},
		{
			name: "exclude takes priority over include",
			cfg: Config{
				Username: "u",
				Include:  &IncludeFilter{Orgs: []string{"myorg"}},
				Exclude:  &ExcludeFilter{Repos: []string{"myorg/secret"}},
			},
			owner:    "myorg",
			repo:     "secret",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.cfg.IsRepoIncluded(tt.owner, tt.repo)
			if got != tt.expected {
				t.Errorf("IsRepoIncluded(%q, %q) = %v, want %v", tt.owner, tt.repo, got, tt.expected)
			}
		})
	}
}

func TestGetRepoOverride(t *testing.T) {
	cfg := Config{
		Username: "u",
		RepoOverrides: map[string]RepoOverride{
			"owner/repo": {DisplayName: "Cool Repo", Description: "A description"},
		},
	}

	override, ok := cfg.GetRepoOverride("owner/repo")
	if !ok {
		t.Fatal("expected override to exist")
	}
	if override.DisplayName != "Cool Repo" {
		t.Errorf("expected DisplayName 'Cool Repo', got %q", override.DisplayName)
	}

	_, ok = cfg.GetRepoOverride("nonexistent/repo")
	if ok {
		t.Error("expected no override for nonexistent repo")
	}
}
