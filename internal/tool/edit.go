package tool

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EditTool implements file editing
type EditTool struct {
	basePath string
}

// NewEditTool creates a new edit tool
func NewEditTool(basePath string) *EditTool {
	return &EditTool{basePath: basePath}
}

// Name returns the tool name
func (t *EditTool) Name() string {
	return "edit"
}

// Description returns the tool description
func (t *EditTool) Description() string {
	return "Edit a file by applying a set of changes. Use this for making modifications to existing files."
}

// Parameters returns the tool parameters
func (t *EditTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Path to the file to edit (relative to project root)",
			},
			"edits": map[string]interface{}{
				"type":        "array",
				"description": "List of edit operations to apply",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"oldText": map[string]interface{}{
							"type":        "string",
							"description": "Text to search for and replace",
						},
						"newText": map[string]interface{}{
							"type":        "string",
							"description": "Text to replace with",
						},
					},
					"required": []string{"oldText", "newText"},
				},
			},
		},
		"required": []string{"path", "edits"},
	}
}

// Execute executes the tool
func (t *EditTool) Execute(ctx context.Context, params map[string]interface{}) (string, error) {
	// Get path
	path, ok := params["path"].(string)
	if !ok {
		return "", fmt.Errorf("path parameter is required")
	}

	// Resolve full path
	fullPath := filepath.Join(t.basePath, path)

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return "", fmt.Errorf("file does not exist: %s", path)
	}

	// Read file
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	fileContent := string(content)

	// Get edits
	editsRaw, ok := params["edits"].([]interface{})
	if !ok {
		return "", fmt.Errorf("edits parameter is required")
	}

	// Apply edits
	modified := fileContent
	editCount := 0

	for i, editRaw := range editsRaw {
		edit, ok := editRaw.(map[string]interface{})
		if !ok {
			return "", fmt.Errorf("edit %d is not a valid object", i)
		}

		oldText, ok := edit["oldText"].(string)
		if !ok {
			return "", fmt.Errorf("edit %d: oldText is required", i)
		}

		newText, ok := edit["newText"].(string)
		if !ok {
			return "", fmt.Errorf("edit %d: newText is required", i)
		}

		// Apply replacement
		if strings.Contains(modified, oldText) {
			modified = strings.Replace(modified, oldText, newText, 1)
			editCount++
		} else {
			return "", fmt.Errorf("edit %d: text not found: %q", i, oldText)
		}
	}

	// Write back
	if err := os.WriteFile(fullPath, []byte(modified), 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return fmt.Sprintf("Successfully applied %d edits to %s", editCount, path), nil
}

func init() {
	Register(&EditTool{})
}
