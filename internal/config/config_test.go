package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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

	if cfg.DateFilter != nil {
		t.Error("expected DateFilter to be nil when omitted")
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

func TestLoadConfigDateFilterAbsolute(t *testing.T) {
	content := `
username: "testuser"
date_filter:
  merged_after: "2024-01-01"
  merged_before: "2024-12-31"
output:
  file: "README.md"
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
	if cfg.DateFilter == nil {
		t.Fatal("expected DateFilter")
	}
	if cfg.DateFilter.MergedAfter != "2024-01-01" {
		t.Errorf("MergedAfter = %q", cfg.DateFilter.MergedAfter)
	}
	if cfg.DateFilter.MergedBefore != "2024-12-31" {
		t.Errorf("MergedBefore = %q", cfg.DateFilter.MergedBefore)
	}
}

func TestLoadConfigDateFilterRelative(t *testing.T) {
	content := `
username: "testuser"
date_filter:
  last_days: 180
output:
  file: "README.md"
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
	if cfg.DateFilter == nil || cfg.DateFilter.LastDays != 180 {
		t.Fatalf("expected last_days 180, got %#v", cfg.DateFilter)
	}
}

func TestLoadConfigDateFilterErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name: "mutual exclusion",
			content: `
username: "testuser"
date_filter:
  last_days: 30
  merged_after: "2024-01-01"
output:
  file: "README.md"
`,
		},
		{
			name: "negative last_days",
			content: `
username: "testuser"
date_filter:
  last_days: -1
output:
  file: "README.md"
`,
		},
		{
			name: "empty date_filter",
			content: `
username: "testuser"
date_filter: {}
output:
  file: "README.md"
`,
		},
		{
			name: "bad merged_after",
			content: `
username: "testuser"
date_filter:
  merged_after: "01-01-2024"
output:
  file: "README.md"
`,
		},
		{
			name: "bad merged_before",
			content: `
username: "testuser"
date_filter:
  merged_before: "not-a-date"
output:
  file: "README.md"
`,
		},
		{
			name: "after after before",
			content: `
username: "testuser"
date_filter:
  merged_after: "2024-12-31"
  merged_before: "2024-01-01"
output:
  file: "README.md"
`,
		},
		{
			name: "last_days zero alone",
			content: `
username: "testuser"
date_filter:
  last_days: 0
output:
  file: "README.md"
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			cfgPath := filepath.Join(tmpDir, ".contributions.yml")
			if err := os.WriteFile(cfgPath, []byte(tt.content), 0644); err != nil {
				t.Fatal(err)
			}
			_, err := Load(cfgPath)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestLoadConfigDateFilterOnlyAfterOrBefore(t *testing.T) {
	for _, content := range []string{
		`
username: "testuser"
date_filter:
  merged_after: "2024-01-01"
output:
  file: "README.md"
`,
		`
username: "testuser"
date_filter:
  merged_before: "2024-12-31"
output:
  file: "README.md"
`,
	} {
		tmpDir := t.TempDir()
		cfgPath := filepath.Join(tmpDir, ".contributions.yml")
		if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(cfgPath); err != nil {
			t.Fatalf("Load() error: %v", err)
		}
	}
}

func TestResolveWindowAbsolute(t *testing.T) {
	df := &DateFilter{
		MergedAfter:  "2024-01-01",
		MergedBefore: "2024-12-31",
	}
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	after, before, err := df.ResolveWindow(now)
	if err != nil {
		t.Fatalf("ResolveWindow: %v", err)
	}
	if after == nil || !after.Equal(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("after = %v", after)
	}
	wantBefore := time.Date(2024, 12, 31, 23, 59, 59, 999999999, time.UTC)
	if before == nil || !before.Equal(wantBefore) {
		t.Errorf("before = %v, want %v", before, wantBefore)
	}
}

func TestResolveWindowLastDays(t *testing.T) {
	df := &DateFilter{LastDays: 10}
	now := time.Date(2024, 6, 15, 12, 30, 0, 0, time.UTC)
	after, before, err := df.ResolveWindow(now)
	if err != nil {
		t.Fatalf("ResolveWindow: %v", err)
	}
	if before != nil {
		t.Errorf("expected open-ended before, got %v", before)
	}
	wantAfter := now.UTC().Add(-10 * 24 * time.Hour)
	if after == nil || !after.Equal(wantAfter) {
		t.Errorf("after = %v, want %v", after, wantAfter)
	}
}

func TestMatchesMergedAt(t *testing.T) {
	now := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)
	df := &DateFilter{
		MergedAfter:  "2024-01-01",
		MergedBefore: "2024-03-31",
	}

	tests := []struct {
		name     string
		df       *DateFilter
		mergedAt time.Time
		want     bool
	}{
		{
			name:     "nil filter always matches",
			df:       nil,
			mergedAt: time.Time{},
			want:     true,
		},
		{
			name:     "zero merged excluded when filter active",
			df:       df,
			mergedAt: time.Time{},
			want:     false,
		},
		{
			name:     "inside window",
			df:       df,
			mergedAt: time.Date(2024, 2, 15, 10, 0, 0, 0, time.UTC),
			want:     true,
		},
		{
			name:     "inclusive start of after day",
			df:       df,
			mergedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			want:     true,
		},
		{
			name:     "inclusive end of before day",
			df:       df,
			mergedAt: time.Date(2024, 3, 31, 23, 59, 59, 999999999, time.UTC),
			want:     true,
		},
		{
			name:     "before window",
			df:       df,
			mergedAt: time.Date(2023, 12, 31, 23, 59, 59, 999999999, time.UTC),
			want:     false,
		},
		{
			name:     "after window",
			df:       df,
			mergedAt: time.Date(2024, 4, 1, 0, 0, 0, 0, time.UTC),
			want:     false,
		},
		{
			name:     "last_days inside",
			df:       &DateFilter{LastDays: 30},
			mergedAt: now.Add(-5 * 24 * time.Hour),
			want:     true,
		},
		{
			name:     "last_days outside",
			df:       &DateFilter{LastDays: 30},
			mergedAt: now.Add(-40 * 24 * time.Hour),
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.df.MatchesMergedAt(tt.mergedAt, now)
			if got != tt.want {
				t.Errorf("MatchesMergedAt(%v) = %v, want %v", tt.mergedAt, got, tt.want)
			}
		})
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
