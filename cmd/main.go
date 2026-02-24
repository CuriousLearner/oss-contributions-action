package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/CuriousLearner/oss-contributions-action/internal/config"
	"github.com/CuriousLearner/oss-contributions-action/internal/generator"
	gh "github.com/CuriousLearner/oss-contributions-action/internal/github"
	"github.com/CuriousLearner/oss-contributions-action/internal/readme"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run() error {
	// Read inputs from environment (set by GitHub Actions).
	token := getEnv("GITHUB_TOKEN", "")
	if token == "" {
		token = getEnv("INPUT_GITHUB_TOKEN", "")
	}
	if token == "" {
		return fmt.Errorf("GITHUB_TOKEN or INPUT_GITHUB_TOKEN is required")
	}

	configPath := getEnv("INPUT_CONFIG_FILE", ".contributions.yml")

	// Load configuration.
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	ctx := context.Background()

	// Create GitHub client and generator.
	client := gh.NewClient(token, cfg)
	gen := generator.New(client, cfg)

	// Generate the markdown.
	log.Printf("Fetching merged PRs for user %s...", cfg.Username)
	markdown, err := gen.Generate(ctx)
	if err != nil {
		return fmt.Errorf("generating markdown: %w", err)
	}

	log.Println("Generated markdown:")
	fmt.Println(markdown)

	// Update the target file.
	log.Printf("Updating %s between markers...", cfg.Output.File)
	if err := readme.Update(cfg.Output.File, cfg.Output.StartMarker, cfg.Output.EndMarker, markdown); err != nil {
		return fmt.Errorf("updating readme: %w", err)
	}

	log.Println("Done! File updated successfully.")

	// Set GitHub Actions output.
	if ghOutput := os.Getenv("GITHUB_OUTPUT"); ghOutput != "" {
		f, err := os.OpenFile(ghOutput, os.O_APPEND|os.O_WRONLY, 0644)
		if err == nil {
			fmt.Fprintf(f, "markdown<<EOF\n%s\nEOF\n", markdown)
			f.Close()
		}
	}

	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
