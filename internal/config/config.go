package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the top-level configuration file (.contributions.yml).
type Config struct {
	// Username is the GitHub username to query PRs for.
	Username string `yaml:"username"`

	// Include defines which repos/orgs to include. If empty, all external merged PRs are included.
	Include *IncludeFilter `yaml:"include,omitempty"`

	// Exclude defines repos/orgs to exclude from the output.
	Exclude *ExcludeFilter `yaml:"exclude,omitempty"`

	// RepoOverrides allows overriding the display name and description for specific repos.
	RepoOverrides map[string]RepoOverride `yaml:"repo_overrides,omitempty"`

	// DateFilter optionally limits included PRs by merge date.
	DateFilter *DateFilter `yaml:"date_filter,omitempty"`

	// Output configures where and how to write the markdown.
	Output OutputConfig `yaml:"output"`
}

// DateFilter limits PRs by merge time. Use either absolute dates or last_days, not both.
type DateFilter struct {
	MergedAfter  string `yaml:"merged_after,omitempty"`  // YYYY-MM-DD
	MergedBefore string `yaml:"merged_before,omitempty"` // YYYY-MM-DD
	LastDays     int    `yaml:"last_days,omitempty"`
}

// IncludeFilter specifies repos or orgs to include.
type IncludeFilter struct {
	// Repos is a list of "owner/repo" strings to include.
	Repos []string `yaml:"repos,omitempty"`

	// Orgs is a list of GitHub org names; all repos under these orgs are included.
	Orgs []string `yaml:"orgs,omitempty"`
}

// ExcludeFilter specifies repos or orgs to exclude.
type ExcludeFilter struct {
	// Repos is a list of "owner/repo" strings to exclude.
	Repos []string `yaml:"repos,omitempty"`

	// Orgs is a list of GitHub org names to exclude.
	Orgs []string `yaml:"orgs,omitempty"`
}

// RepoOverride allows customizing the display of a specific repository.
type RepoOverride struct {
	// DisplayName overrides the repo name shown in the heading (e.g., "Visual Studio Code" instead of "vscode").
	DisplayName string `yaml:"display_name,omitempty"`

	// Description overrides the GitHub repo description (e.g., "Redis client library for Java").
	Description string `yaml:"description,omitempty"`
}

// OutputConfig controls where and how the markdown is written.
type OutputConfig struct {
	// File is the path to the file to update (e.g., "README.md").
	File string `yaml:"file"`

	// StartMarker is the HTML comment that marks the beginning of the contributions section.
	StartMarker string `yaml:"start_marker"`

	// EndMarker is the HTML comment that marks the end of the contributions section.
	EndMarker string `yaml:"end_marker"`

	// Heading is the markdown heading to use (default: "## Open-Source Contributions").
	Heading string `yaml:"heading,omitempty"`
}

// Load reads and parses a config file from the given path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file %s: %w", path, err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file %s: %w", path, err)
	}

	cfg.applyDefaults()

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Output.StartMarker == "" {
		c.Output.StartMarker = "<!-- OSS_CONTRIBUTIONS_START -->"
	}
	if c.Output.EndMarker == "" {
		c.Output.EndMarker = "<!-- OSS_CONTRIBUTIONS_END -->"
	}
	if c.Output.File == "" {
		c.Output.File = "README.md"
	}
	if c.Output.Heading == "" {
		c.Output.Heading = "## Open-Source Contributions"
	}
}

func (c *Config) validate() error {
	if c.Username == "" {
		return fmt.Errorf("username is required")
	}
	if err := c.validateDateFilter(); err != nil {
		return err
	}
	return nil
}

func (c *Config) validateDateFilter() error {
	df := c.DateFilter
	if df == nil {
		return nil
	}

	hasAfter := df.MergedAfter != ""
	hasBefore := df.MergedBefore != ""
	hasAbsolute := hasAfter || hasBefore
	hasRelative := df.LastDays > 0

	if df.LastDays < 0 {
		return fmt.Errorf("date_filter.last_days must be >= 0")
	}
	if hasRelative && hasAbsolute {
		return fmt.Errorf("date_filter: use either last_days or merged_after/merged_before, not both")
	}
	if !hasRelative && !hasAbsolute {
		return fmt.Errorf("date_filter requires last_days or merged_after/merged_before")
	}

	var afterDay, beforeDay time.Time
	if hasAfter {
		t, err := parseDateUTC(df.MergedAfter)
		if err != nil {
			return fmt.Errorf("date_filter.merged_after: %w", err)
		}
		afterDay = t
	}
	if hasBefore {
		t, err := parseDateUTC(df.MergedBefore)
		if err != nil {
			return fmt.Errorf("date_filter.merged_before: %w", err)
		}
		beforeDay = t
	}
	if hasAfter && hasBefore && afterDay.After(beforeDay) {
		return fmt.Errorf("date_filter.merged_after (%s) is after merged_before (%s)", df.MergedAfter, df.MergedBefore)
	}

	return nil
}

// parseDateUTC parses a strict YYYY-MM-DD date in UTC.
func parseDateUTC(s string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", s, time.UTC)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q: must be YYYY-MM-DD", s)
	}
	return t, nil
}

// ResolveWindow returns the inclusive merge-time window for this filter.
// last_days N: after = now.UTC() minus N days, before = nil (open end).
// merged_after: start of that UTC day (00:00:00).
// merged_before: end of that UTC day (23:59:59.999999999), inclusive.
func (df *DateFilter) ResolveWindow(now time.Time) (afterInclusive, beforeInclusive *time.Time, err error) {
	if df == nil {
		return nil, nil, nil
	}

	hasAfter := df.MergedAfter != ""
	hasBefore := df.MergedBefore != ""
	hasAbsolute := hasAfter || hasBefore
	hasRelative := df.LastDays > 0

	if df.LastDays < 0 {
		return nil, nil, fmt.Errorf("date_filter.last_days must be >= 0")
	}
	if hasRelative && hasAbsolute {
		return nil, nil, fmt.Errorf("date_filter: use either last_days or merged_after/merged_before, not both")
	}
	if !hasRelative && !hasAbsolute {
		return nil, nil, fmt.Errorf("date_filter requires last_days or merged_after/merged_before")
	}

	if hasRelative {
		after := now.UTC().Add(-time.Duration(df.LastDays) * 24 * time.Hour)
		return &after, nil, nil
	}

	if hasAfter {
		t, err := parseDateUTC(df.MergedAfter)
		if err != nil {
			return nil, nil, fmt.Errorf("date_filter.merged_after: %w", err)
		}
		afterInclusive = &t
	}
	if hasBefore {
		t, err := parseDateUTC(df.MergedBefore)
		if err != nil {
			return nil, nil, fmt.Errorf("date_filter.merged_before: %w", err)
		}
		// Inclusive end-of-day in UTC.
		end := t.Add(24*time.Hour - time.Nanosecond)
		beforeInclusive = &end
	}
	if afterInclusive != nil && beforeInclusive != nil && afterInclusive.After(*beforeInclusive) {
		return nil, nil, fmt.Errorf("date_filter.merged_after (%s) is after merged_before (%s)", df.MergedAfter, df.MergedBefore)
	}

	return afterInclusive, beforeInclusive, nil
}

// MatchesMergedAt reports whether mergedAt falls within the filter window.
// When the filter is active, a zero mergedAt is excluded (fail closed).
func (df *DateFilter) MatchesMergedAt(mergedAt time.Time, now time.Time) bool {
	if df == nil {
		return true
	}
	if mergedAt.IsZero() {
		return false
	}
	after, before, err := df.ResolveWindow(now)
	if err != nil {
		return false
	}
	if after != nil && mergedAt.Before(*after) {
		return false
	}
	if before != nil && mergedAt.After(*before) {
		return false
	}
	return true
}

// IsRepoIncluded checks whether a given "owner/repo" should be included based on filters.
func (c *Config) IsRepoIncluded(owner, repo string) bool {
	fullName := owner + "/" + repo

	// Check exclusions first.
	if c.Exclude != nil {
		for _, r := range c.Exclude.Repos {
			if r == fullName {
				return false
			}
		}
		for _, o := range c.Exclude.Orgs {
			if o == owner {
				return false
			}
		}
	}

	// If no include filter, everything (not excluded) is included.
	if c.Include == nil || (len(c.Include.Repos) == 0 && len(c.Include.Orgs) == 0) {
		return true
	}

	// Check include list.
	for _, r := range c.Include.Repos {
		if r == fullName {
			return true
		}
	}
	for _, o := range c.Include.Orgs {
		if o == owner {
			return true
		}
	}

	return false
}

// GetRepoOverride returns the override for a given "owner/repo", if any.
func (c *Config) GetRepoOverride(fullName string) (RepoOverride, bool) {
	o, ok := c.RepoOverrides[fullName]
	return o, ok
}
