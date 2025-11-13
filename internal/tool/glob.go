package tool

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// GlobTool implements file pattern matching
type GlobTool struct {
	basePath string
}

// NewGlobTool creates a new glob tool
func NewGlobTool(basePath string) *GlobTool {
	return &GlobTool{basePath: basePath}
}

// Name returns the tool name
func (t *GlobTool) Name() string {
	return "glob"
}

// Description returns the tool description
func (t *GlobTool) Description() string {
	return "Search for files matching a pattern using glob syntax. Supports wildcards like *, **, and ?."
}

// Parameters returns the tool parameters
func (t *GlobTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"pattern": map[string]interface{}{
				"type":        "string",
				"description": "Glob pattern to match files (e.g., '**/*.go', 'src/**/*.ts')",
			},
		},
		"required": []string{"pattern"},
	}
}

// Execute executes the tool
func (t *GlobTool) Execute(ctx context.Context, params map[string]interface{}) (string, error) {
	// Get pattern
	pattern, ok := params["pattern"].(string)
	if !ok {
		return "", fmt.Errorf("pattern parameter is required")
	}

	// Resolve full pattern
	fullPattern := filepath.Join(t.basePath, pattern)

	// Match files
	matches, err := filepath.Glob(fullPattern)
	if err != nil {
		return "", fmt.Errorf("failed to match pattern: %w", err)
	}

	if len(matches) == 0 {
		return "No files matched the pattern", nil
	}

	// Convert to relative paths
	relMatches := make([]string, 0, len(matches))
	for _, match := range matches {
		rel, err := filepath.Rel(t.basePath, match)
		if err != nil {
			rel = match
		}
		relMatches = append(relMatches, rel)
	}

	// Format output
	var result strings.Builder
	result.WriteString(fmt.Sprintf("Found %d matches:\n", len(relMatches)))
	for _, match := range relMatches {
		result.WriteString(fmt.Sprintf("  %s\n", match))
	}

	return result.String(), nil
}

func init() {
	Register(&GlobTool{})
}
