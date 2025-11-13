package tool

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// GrepTool implements text search
type GrepTool struct {
	basePath string
}

// NewGrepTool creates a new grep tool
func NewGrepTool(basePath string) *GrepTool {
	return &GrepTool{basePath: basePath}
}

// Name returns the tool name
func (t *GrepTool) Name() string {
	return "grep"
}

// Description returns the tool description
func (t *GrepTool) Description() string {
	return "Search for text patterns in files. Supports regular expressions and can search recursively."
}

// Parameters returns the tool parameters
func (t *GrepTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"pattern": map[string]interface{}{
				"type":        "string",
				"description": "Text pattern or regex to search for",
			},
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Path to search in (file or directory, relative to project root)",
			},
			"regex": map[string]interface{}{
				"type":        "boolean",
				"description": "Whether the pattern is a regular expression (default: false)",
			},
			"recursive": map[string]interface{}{
				"type":        "boolean",
				"description": "Search recursively in directories (default: true)",
			},
			"maxResults": map[string]interface{}{
				"type":        "number",
				"description": "Maximum number of results to return (default: 100)",
			},
		},
		"required": []string{"pattern", "path"},
	}
}

// Execute executes the tool
func (t *GrepTool) Execute(ctx context.Context, params map[string]interface{}) (string, error) {
	// Get pattern
	pattern, ok := params["pattern"].(string)
	if !ok {
		return "", fmt.Errorf("pattern parameter is required")
	}

	// Get path
	searchPath, ok := params["path"].(string)
	if !ok {
		return "", fmt.Errorf("path parameter is required")
	}

	// Get options
	useRegex := false
	if v, ok := params["regex"].(bool); ok {
		useRegex = v
	}

	recursive := true
	if v, ok := params["recursive"].(bool); ok {
		recursive = v
	}

	maxResults := 100
	if v, ok := params["maxResults"].(float64); ok {
		maxResults = int(v)
	}

	// Compile regex if needed
	var regex *regexp.Regexp
	var err error
	if useRegex {
		regex, err = regexp.Compile(pattern)
		if err != nil {
			return "", fmt.Errorf("invalid regex pattern: %w", err)
		}
	}

	// Resolve full path
	fullPath := filepath.Join(t.basePath, searchPath)

	// Check if path exists
	info, err := os.Stat(fullPath)
	if os.IsNotExist(err) {
		return "", fmt.Errorf("path does not exist: %s", searchPath)
	}

	// Search
	var results []SearchResult
	if info.IsDir() {
		results, err = t.searchDirectory(fullPath, pattern, regex, recursive, maxResults)
	} else {
		results, err = t.searchFile(fullPath, pattern, regex, maxResults)
	}

	if err != nil {
		return "", err
	}

	if len(results) == 0 {
		return "No matches found", nil
	}

	// Format output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("Found %d matches:\n\n", len(results)))

	for _, result := range results {
		relPath, _ := filepath.Rel(t.basePath, result.File)
		output.WriteString(fmt.Sprintf("%s:%d: %s\n", relPath, result.Line, result.Text))
	}

	if len(results) >= maxResults {
		output.WriteString(fmt.Sprintf("\n(Limited to %d results)\n", maxResults))
	}

	return output.String(), nil
}

// SearchResult represents a search result
type SearchResult struct {
	File string
	Line int
	Text string
}

func (t *GrepTool) searchFile(filePath, pattern string, regex *regexp.Regexp, maxResults int) ([]SearchResult, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	var results []SearchResult

	for i, line := range lines {
		if len(results) >= maxResults {
			break
		}

		match := false
		if regex != nil {
			match = regex.MatchString(line)
		} else {
			match = strings.Contains(line, pattern)
		}

		if match {
			results = append(results, SearchResult{
				File: filePath,
				Line: i + 1,
				Text: strings.TrimSpace(line),
			})
		}
	}

	return results, nil
}

func (t *GrepTool) searchDirectory(dirPath, pattern string, regex *regexp.Regexp, recursive bool, maxResults int) ([]SearchResult, error) {
	var results []SearchResult

	walkFn := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files with errors
		}

		if info.IsDir() {
			if !recursive && path != dirPath {
				return filepath.SkipDir
			}
			return nil
		}

		// Only search text files
		if !isTextFile(path) {
			return nil
		}

		fileResults, err := t.searchFile(path, pattern, regex, maxResults-len(results))
		if err != nil {
			return nil // Skip files with errors
		}

		results = append(results, fileResults...)

		if len(results) >= maxResults {
			return filepath.SkipAll
		}

		return nil
	}

	if err := filepath.Walk(dirPath, walkFn); err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	return results, nil
}

func isTextFile(path string) bool {
	ext := filepath.Ext(path)
	textExts := []string{
		".go", ".py", ".js", ".ts", ".java", ".c", ".cpp", ".h", ".hpp",
		".txt", ".md", ".json", ".yaml", ".yml", ".xml", ".html", ".css",
		".sh", ".bash", ".zsh", ".fish", ".rs", ".rb", ".php", ".sql",
	}

	for _, textExt := range textExts {
		if ext == textExt {
			return true
		}
	}

	return false
}

// TODO: Implement global registry if needed
// func init() {
// 	Register(&GrepTool{})
// }
