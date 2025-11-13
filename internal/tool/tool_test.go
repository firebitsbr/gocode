package tool

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadTool_Execute(t *testing.T) {
	// Create temp file for testing
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	testContent := "Hello, World!"

	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	tool := &ReadTool{}

	tests := []struct {
		name    string
		params  map[string]any
		want    string
		wantErr bool
	}{
		{
			name: "valid file",
			params: map[string]any{
				"filePath": testFile,
			},
			want:    testContent,
			wantErr: false,
		},
		{
			name:    "missing filePath",
			params:  map[string]any{},
			wantErr: true,
		},
		{
			name: "non-existent file",
			params: map[string]any{
				"filePath": filepath.Join(tmpDir, "nonexistent.txt"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tool.Execute(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("ReadTool.Execute() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result.Output != tt.want {
				t.Errorf("ReadTool.Execute() output = %v, want %v", result.Output, tt.want)
			}
		})
	}
}

func TestWriteTool_Execute(t *testing.T) {
	tmpDir := t.TempDir()

	tool := &WriteTool{}

	tests := []struct {
		name    string
		params  map[string]any
		wantErr bool
	}{
		{
			name: "valid write",
			params: map[string]any{
				"filePath": filepath.Join(tmpDir, "output.txt"),
				"content":  "test content",
			},
			wantErr: false,
		},
		{
			name: "missing filePath",
			params: map[string]any{
				"content": "test",
			},
			wantErr: true,
		},
		{
			name: "missing content",
			params: map[string]any{
				"filePath": filepath.Join(tmpDir, "output.txt"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tool.Execute(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("WriteTool.Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			// Verify file was written
			if !tt.wantErr {
				filePath := tt.params["filePath"].(string)
				content, err := os.ReadFile(filePath)
				if err != nil {
					t.Errorf("failed to read written file: %v", err)
				}
				expectedContent := tt.params["content"].(string)
				if string(content) != expectedContent {
					t.Errorf("file content = %v, want %v", string(content), expectedContent)
				}
			}
		})
	}
}

func TestBashTool_Execute(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewBashTool(tmpDir)

	tests := []struct {
		name    string
		params  map[string]any
		wantErr bool
	}{
		{
			name: "simple echo",
			params: map[string]any{
				"command": "echo 'hello'",
			},
			wantErr: false,
		},
		{
			name:    "missing command",
			params:  map[string]any{},
			wantErr: true,
		},
		{
			name: "invalid command",
			params: map[string]any{
				"command": "nonexistentcommand12345",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tool.Execute(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("BashTool.Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
