package tool

import (
	"fmt"
	"os"
	"path/filepath"
)

// WriteTool implements file writing
type WriteTool struct{}

// Name returns the tool name
func (t *WriteTool) Name() string {
	return "write"
}

// Description returns the tool description
func (t *WriteTool) Description() string {
	return "Write content to a file, creating it if it doesn't exist"
}

// Parameters returns the tool parameters
func (t *WriteTool) Parameters() map[string]any {
	return map[string]any{
		"filePath": map[string]any{
			"type":        "string",
			"description": "The absolute path to the file to write",
		},
		"content": map[string]any{
			"type":        "string",
			"description": "The content to write to the file",
		},
	}
}

// Execute executes the tool
func (t *WriteTool) Execute(params map[string]any) (ToolResult, error) {
	filePath, ok := params["filePath"].(string)
	if !ok {
		return ToolResult{}, fmt.Errorf("filePath is required")
	}

	content, ok := params["content"].(string)
	if !ok {
		return ToolResult{}, fmt.Errorf("content is required")
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return ToolResult{
			Error: fmt.Sprintf("failed to create directory: %v", err),
		}, err
	}

	// Write file
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return ToolResult{
			Error: fmt.Sprintf("failed to write file: %v", err),
		}, err
	}

	return ToolResult{
		Title:  filepath.Base(filePath),
		Output: fmt.Sprintf("Successfully wrote %d bytes to %s", len(content), filePath),
		Metadata: map[string]any{
			"path": filePath,
			"size": len(content),
		},
	}, nil
}
