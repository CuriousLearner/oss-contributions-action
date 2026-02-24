package readme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplaceSection(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		start       string
		end         string
		newContent  string
		expected    string
		expectError bool
	}{
		{
			name: "basic replacement",
			content: `# My README

<!-- OSS_CONTRIBUTIONS_START -->
old content here
<!-- OSS_CONTRIBUTIONS_END -->

## Footer`,
			start:      "<!-- OSS_CONTRIBUTIONS_START -->",
			end:        "<!-- OSS_CONTRIBUTIONS_END -->",
			newContent: "## Open-Source Contributions\n\nnew content",
			expected: `# My README

<!-- OSS_CONTRIBUTIONS_START -->

## Open-Source Contributions

new content

<!-- OSS_CONTRIBUTIONS_END -->

## Footer`,
			expectError: false,
		},
		{
			name:        "missing start marker",
			content:     "no markers here",
			start:       "<!-- START -->",
			end:         "<!-- END -->",
			newContent:  "test",
			expectError: true,
		},
		{
			name:        "missing end marker",
			content:     "<!-- START -->\nsome content",
			start:       "<!-- START -->",
			end:         "<!-- END -->",
			newContent:  "test",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := replaceSection(tt.content, tt.start, tt.end, tt.newContent)
			if tt.expectError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tt.expected {
				t.Errorf("unexpected result:\ngot:\n%s\n\nwant:\n%s", result, tt.expected)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "README.md")

	original := `# Hello

<!-- START -->
old stuff
<!-- END -->

Done.`

	if err := os.WriteFile(filePath, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}

	err := Update(filePath, "<!-- START -->", "<!-- END -->", "new stuff")
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatal(err)
	}

	result := string(data)
	if !strings.Contains(result, "new stuff") {
		t.Error("expected 'new stuff' in updated file")
	}
	if strings.Contains(result, "old stuff") {
		t.Error("'old stuff' should have been replaced")
	}
}
