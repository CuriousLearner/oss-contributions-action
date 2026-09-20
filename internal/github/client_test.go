package github

import (
	"strings"
	"testing"
	"time"

	"github.com/CuriousLearner/oss-contributions-action/internal/config"
)

func TestBuildSearchQueryNoFilter(t *testing.T) {
	cfg := &config.Config{Username: "alice"}
	now := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)
	q, err := buildSearchQuery(cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	want := "type:pr author:alice is:merged -user:alice"
	if q != want {
		t.Errorf("query = %q, want %q", q, want)
	}
	if strings.Contains(q, "merged:") {
		t.Errorf("unexpected merged qualifier in %q", q)
	}
}

func TestBuildSearchQueryAbsolute(t *testing.T) {
	cfg := &config.Config{
		Username: "alice",
		DateFilter: &config.DateFilter{
			MergedAfter:  "2024-01-01",
			MergedBefore: "2024-12-31",
		},
	}
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	q, err := buildSearchQuery(cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(q, "merged:>=2024-01-01") {
		t.Errorf("missing after qualifier: %q", q)
	}
	if !strings.Contains(q, "merged:<=2024-12-31") {
		t.Errorf("missing before qualifier: %q", q)
	}
}

func TestBuildSearchQueryLastDays(t *testing.T) {
	cfg := &config.Config{
		Username:   "alice",
		DateFilter: &config.DateFilter{LastDays: 7},
	}
	now := time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)
	q, err := buildSearchQuery(cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	// now - 7 days = 2024-06-08
	if !strings.Contains(q, "merged:>=2024-06-08") {
		t.Errorf("missing after qualifier: %q", q)
	}
	if strings.Contains(q, "merged:<=") {
		t.Errorf("unexpected before qualifier for last_days: %q", q)
	}
}

func TestBuildSearchQueryOnlyAfter(t *testing.T) {
	cfg := &config.Config{
		Username:   "alice",
		DateFilter: &config.DateFilter{MergedAfter: "2023-05-01"},
	}
	q, err := buildSearchQuery(cfg, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(q, "merged:>=2023-05-01") {
		t.Errorf("query = %q", q)
	}
	if strings.Contains(q, "merged:<=") {
		t.Errorf("unexpected before: %q", q)
	}
}

func TestParseRepoFromURL(t *testing.T) {
	owner, repo, err := parseRepoFromURL("https://github.com/redisson/redisson/pull/6300")
	if err != nil {
		t.Fatal(err)
	}
	if owner != "redisson" || repo != "redisson" {
		t.Errorf("got %s/%s", owner, repo)
	}
}
