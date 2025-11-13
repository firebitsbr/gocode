package tool

import (
	"fmt"
	"os"
	"path/filepath"
)

// ReadTool implements file reading
type ReadTool struct{}

// Name returns the tool name
func (t *ReadTool) Name() string {
	return "read"
}

// Description returns the tool description
func (t *ReadTool) Description() string {
	return "Read the contents of a file"
}

// Parameters returns the tool parameters
func (t *ReadTool) Parameters() map[string]any {
	return map[string]any{
		"filePath": map[string]any{
			"type":        "string",
			"description": "The path to the file to read",
		},
		"offset": map[string]any{
			"type":        "integer",
			"description": "The line number to start reading from (0-based)",
			"optional":    true,
		},
		"limit": map[string]any{
			"type":        "integer",
			"description": "The number of lines to read",
			"optional":    true,
		},
	}
}

// Execute executes the tool
func (t *ReadTool) Execute(params map[string]any) (ToolResult, error) {
	filePath, ok := params["filePath"].(string)
	if !ok {
		return ToolResult{}, fmt.Errorf("filePath is required")
	}

	// Read file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return ToolResult{
			Error: fmt.Sprintf("failed to read file: %v", err),
		}, err
	}

	return ToolResult{
		Title:  filepath.Base(filePath),
		Output: string(content),
		Metadata: map[string]any{
			"path": filePath,
			"size": len(content),
		},
	}, nil
}
