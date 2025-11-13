package tool

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ListTool implements directory listing
type ListTool struct {
	basePath string
}

// NewListTool creates a new list tool
func NewListTool(basePath string) *ListTool {
	return &ListTool{basePath: basePath}
}

// Name returns the tool name
func (t *ListTool) Name() string {
	return "list"
}

// Description returns the tool description
func (t *ListTool) Description() string {
	return "List files and directories at a given path. Shows file sizes and types."
}

// Parameters returns the tool parameters
func (t *ListTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Path to list (relative to project root, default: '.')",
			},
			"recursive": map[string]interface{}{
				"type":        "boolean",
				"description": "List recursively (default: false)",
			},
		},
	}
}

// Execute executes the tool
func (t *ListTool) Execute(ctx context.Context, params map[string]interface{}) (string, error) {
	// Get path
	path := "."
	if p, ok := params["path"].(string); ok {
		path = p
	}

	// Get recursive option
	recursive := false
	if r, ok := params["recursive"].(bool); ok {
		recursive = r
	}

	// Resolve full path
	fullPath := filepath.Join(t.basePath, path)

	// Check if path exists
	info, err := os.Stat(fullPath)
	if os.IsNotExist(err) {
		return "", fmt.Errorf("path does not exist: %s", path)
	}

	// List
	var result strings.Builder

	if !info.IsDir() {
		// Single file
		result.WriteString(fmt.Sprintf("%s (%d bytes)\n", path, info.Size()))
		return result.String(), nil
	}

	// Directory
	if recursive {
		result.WriteString(fmt.Sprintf("Contents of %s (recursive):\n\n", path))
		if err := t.listRecursive(fullPath, &result, ""); err != nil {
			return "", err
		}
	} else {
		result.WriteString(fmt.Sprintf("Contents of %s:\n\n", path))
		if err := t.listDir(fullPath, &result); err != nil {
			return "", err
		}
	}

	return result.String(), nil
}

func (t *ListTool) listDir(dirPath string, output *strings.Builder) error {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("failed to read directory: %w", err)
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		relPath, _ := filepath.Rel(t.basePath, filepath.Join(dirPath, entry.Name()))

		if entry.IsDir() {
			output.WriteString(fmt.Sprintf("📁 %s/\n", relPath))
		} else {
			size := formatSize(info.Size())
			output.WriteString(fmt.Sprintf("📄 %s (%s)\n", relPath, size))
		}
	}

	return nil
}

func (t *ListTool) listRecursive(dirPath string, output *strings.Builder, indent string) error {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("failed to read directory: %w", err)
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		relPath, _ := filepath.Rel(t.basePath, filepath.Join(dirPath, entry.Name()))

		if entry.IsDir() {
			output.WriteString(fmt.Sprintf("%s📁 %s/\n", indent, relPath))
			if err := t.listRecursive(filepath.Join(dirPath, entry.Name()), output, indent+"  "); err != nil {
				return err
			}
		} else {
			size := formatSize(info.Size())
			output.WriteString(fmt.Sprintf("%s📄 %s (%s)\n", indent, relPath, size))
		}
	}

	return nil
}

func formatSize(size int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case size >= GB:
		return fmt.Sprintf("%.2f GB", float64(size)/GB)
	case size >= MB:
		return fmt.Sprintf("%.2f MB", float64(size)/MB)
	case size >= KB:
		return fmt.Sprintf("%.2f KB", float64(size)/KB)
	default:
		return fmt.Sprintf("%d B", size)
	}
}

// TODO: Implement global registry if needed
// func init() {
// 	Register(&ListTool{})
// }
