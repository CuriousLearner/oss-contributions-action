package config

import (
	"fmt"
	"os"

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

	// Output configures where and how to write the markdown.
	Output OutputConfig `yaml:"output"`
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
	return nil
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
