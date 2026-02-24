package github

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	gh "github.com/google/go-github/v60/github"
	"golang.org/x/oauth2"

	"github.com/CuriousLearner/oss-contributions-action/internal/config"
)

// PR represents a single merged pull request.
type PR struct {
	Number int
	Title  string
	URL    string
	Repo   string // "owner/repo"
	Owner  string
}

// RepoInfo holds metadata about a repository.
type RepoInfo struct {
	FullName    string
	Description string
	URL         string
}

// Client wraps the GitHub API client.
type Client struct {
	client *gh.Client
	cfg    *config.Config
}

// NewClient creates a new GitHub API client using the provided token.
func NewClient(token string, cfg *config.Config) *Client {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	return &Client{
		client: gh.NewClient(tc),
		cfg:    cfg,
	}
}

// FetchMergedPRs searches for all merged PRs by the configured username in external repos.
func (c *Client) FetchMergedPRs(ctx context.Context) ([]PR, error) {
	var allPRs []PR

	query := fmt.Sprintf("type:pr author:%s is:merged -user:%s", c.cfg.Username, c.cfg.Username)
	opts := &gh.SearchOptions{
		Sort:  "created",
		Order: "desc",
		ListOptions: gh.ListOptions{
			PerPage: 100,
		},
	}

	for {
		result, resp, err := c.client.Search.Issues(ctx, query, opts)
		if err != nil {
			// Handle rate limiting.
			if _, ok := err.(*gh.RateLimitError); ok {
				log.Println("Rate limited, waiting 60s...")
				time.Sleep(60 * time.Second)
				continue
			}
			return nil, fmt.Errorf("searching PRs: %w", err)
		}

		for _, issue := range result.Issues {
			owner, repo, err := parseRepoFromURL(issue.GetHTMLURL())
			if err != nil {
				log.Printf("Skipping PR %s: %v", issue.GetHTMLURL(), err)
				continue
			}

			fullName := owner + "/" + repo

			if !c.cfg.IsRepoIncluded(owner, repo) {
				continue
			}

			allPRs = append(allPRs, PR{
				Number: issue.GetNumber(),
				Title:  issue.GetTitle(),
				URL:    issue.GetHTMLURL(),
				Repo:   fullName,
				Owner:  owner,
			})
		}

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allPRs, nil
}

// FetchRepoInfo fetches metadata for a repository.
func (c *Client) FetchRepoInfo(ctx context.Context, owner, repo string) (*RepoInfo, error) {
	r, _, err := c.client.Repositories.Get(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("fetching repo %s/%s: %w", owner, repo, err)
	}

	return &RepoInfo{
		FullName:    r.GetFullName(),
		Description: r.GetDescription(),
		URL:         r.GetHTMLURL(),
	}, nil
}

// parseRepoFromURL extracts owner and repo from a GitHub PR URL.
// e.g., "https://github.com/redisson/redisson/pull/6300" -> ("redisson", "redisson")
func parseRepoFromURL(url string) (string, string, error) {
	// URL format: https://github.com/{owner}/{repo}/pull/{number}
	parts := strings.Split(strings.TrimPrefix(url, "https://github.com/"), "/")
	if len(parts) < 4 {
		return "", "", fmt.Errorf("unexpected PR URL format: %s", url)
	}
	return parts[0], parts[1], nil
}
