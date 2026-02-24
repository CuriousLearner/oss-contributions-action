package generator

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/CuriousLearner/oss-contributions-action/internal/config"
	gh "github.com/CuriousLearner/oss-contributions-action/internal/github"
)

// Generator produces the markdown output from fetched PRs.
type Generator struct {
	client *gh.Client
	cfg    *config.Config
}

// New creates a new Generator.
func New(client *gh.Client, cfg *config.Config) *Generator {
	return &Generator{
		client: client,
		cfg:    cfg,
	}
}

// repoGroup holds PRs grouped under a single repository.
type repoGroup struct {
	FullName    string
	DisplayName string
	Description string
	RepoURL     string
	PRs         []gh.PR
}

// Generate fetches PRs and produces the markdown string.
func (g *Generator) Generate(ctx context.Context) (string, error) {
	prs, err := g.client.FetchMergedPRs(ctx)
	if err != nil {
		return "", fmt.Errorf("fetching PRs: %w", err)
	}

	if len(prs) == 0 {
		return g.cfg.Output.Heading + "\n\nNo contributions found.\n", nil
	}

	groups, err := g.groupByRepo(ctx, prs)
	if err != nil {
		return "", fmt.Errorf("grouping PRs: %w", err)
	}

	return g.renderMarkdown(groups), nil
}

// groupByRepo groups PRs by repository and fetches repo metadata.
func (g *Generator) groupByRepo(ctx context.Context, prs []gh.PR) ([]repoGroup, error) {
	grouped := make(map[string]*repoGroup)
	repoOrder := []string{}

	for _, pr := range prs {
		if _, exists := grouped[pr.Repo]; !exists {
			grouped[pr.Repo] = &repoGroup{
				FullName: pr.Repo,
			}
			repoOrder = append(repoOrder, pr.Repo)
		}
		grouped[pr.Repo].PRs = append(grouped[pr.Repo].PRs, pr)
	}

	// Fetch repo info and apply overrides.
	for fullName, group := range grouped {
		parts := strings.SplitN(fullName, "/", 2)
		if len(parts) != 2 {
			continue
		}

		// Fetch GitHub repo info for description and URL.
		info, err := g.client.FetchRepoInfo(ctx, parts[0], parts[1])
		if err != nil {
			log.Printf("Warning: could not fetch repo info for %s: %v", fullName, err)
			group.DisplayName = parts[1]
			group.RepoURL = fmt.Sprintf("https://github.com/%s", fullName)
		} else {
			group.DisplayName = parts[1]
			group.Description = info.Description
			group.RepoURL = info.URL
		}

		// Apply config overrides.
		if override, ok := g.cfg.GetRepoOverride(fullName); ok {
			if override.DisplayName != "" {
				group.DisplayName = override.DisplayName
			}
			if override.Description != "" {
				group.Description = override.Description
			}
		}
	}

	// Sort repos alphabetically by display name for consistent output.
	sort.Slice(repoOrder, func(i, j int) bool {
		return strings.ToLower(grouped[repoOrder[i]].DisplayName) <
			strings.ToLower(grouped[repoOrder[j]].DisplayName)
	})

	result := make([]repoGroup, 0, len(repoOrder))
	for _, name := range repoOrder {
		result = append(result, *grouped[name])
	}

	return result, nil
}

// renderMarkdown produces the final markdown string.
func (g *Generator) renderMarkdown(groups []repoGroup) string {
	var sb strings.Builder

	sb.WriteString(g.cfg.Output.Heading)
	sb.WriteString("\n\n")

	for i, group := range groups {
		// Repo heading with link.
		header := fmt.Sprintf("[%s](%s)", group.DisplayName, group.RepoURL)
		if group.Description != "" {
			header += fmt.Sprintf(" (%s)", group.Description)
		}
		sb.WriteString("**" + header + "**\n\n")

		// List PRs.
		for _, pr := range group.PRs {
			sb.WriteString(fmt.Sprintf("* [#%d](%s): %s\n", pr.Number, pr.URL, pr.Title))
		}

		if i < len(groups)-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}
