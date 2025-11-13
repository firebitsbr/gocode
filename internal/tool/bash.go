package tool

import (
	"bytes"
	"fmt"
	"os/exec"
)

// BashTool implements bash command execution
type BashTool struct {
	workDir string
}

// NewBashTool creates a new bash tool
func NewBashTool(workDir string) *BashTool {
	return &BashTool{
		workDir: workDir,
	}
}

// Name returns the tool name
func (t *BashTool) Name() string {
	return "bash"
}

// Description returns the tool description
func (t *BashTool) Description() string {
	return "Execute a bash command in the project directory"
}

// Parameters returns the tool parameters
func (t *BashTool) Parameters() map[string]any {
	return map[string]any{
		"command": map[string]any{
			"type":        "string",
			"description": "The bash command to execute",
		},
	}
}

// Execute executes the tool
func (t *BashTool) Execute(params map[string]any) (ToolResult, error) {
	command, ok := params["command"].(string)
	if !ok {
		return ToolResult{}, fmt.Errorf("command is required")
	}

	// Execute command
	cmd := exec.Command("bash", "-c", command)
	cmd.Dir = t.workDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	output := stdout.String()
	if stderr.Len() > 0 {
		output += "\n" + stderr.String()
	}

	result := ToolResult{
		Title:  command,
		Output: output,
		Metadata: map[string]any{
			"command": command,
			"workdir": t.workDir,
		},
	}

	if err != nil {
		result.Error = err.Error()
		return result, err
	}

	return result, nil
}
