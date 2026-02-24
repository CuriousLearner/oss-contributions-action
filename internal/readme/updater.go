package readme

import (
	"fmt"
	"os"
	"strings"
)

// Update reads the target file, replaces content between the start and end markers
// with the new content, and writes the file back.
func Update(filePath, startMarker, endMarker, newContent string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("reading file %s: %w", filePath, err)
	}

	original := string(data)
	updated, err := replaceSection(original, startMarker, endMarker, newContent)
	if err != nil {
		return err
	}

	if err := os.WriteFile(filePath, []byte(updated), 0644); err != nil {
		return fmt.Errorf("writing file %s: %w", filePath, err)
	}

	return nil
}

// replaceSection replaces everything between startMarker and endMarker (inclusive)
// with the markers wrapping the new content.
func replaceSection(content, startMarker, endMarker, newContent string) (string, error) {
	startIdx := strings.Index(content, startMarker)
	if startIdx == -1 {
		return "", fmt.Errorf("start marker %q not found in file", startMarker)
	}

	endIdx := strings.Index(content, endMarker)
	if endIdx == -1 {
		return "", fmt.Errorf("end marker %q not found in file", endMarker)
	}

	if endIdx < startIdx {
		return "", fmt.Errorf("end marker appears before start marker")
	}

	var sb strings.Builder
	sb.WriteString(content[:startIdx])
	sb.WriteString(startMarker)
	sb.WriteString("\n\n")
	sb.WriteString(newContent)
	sb.WriteString("\n\n")
	sb.WriteString(endMarker)
	sb.WriteString(content[endIdx+len(endMarker):])

	return sb.String(), nil
}
