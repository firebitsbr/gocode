package tool

// Tool represents a tool that can be used by agents
type Tool interface {
	Name() string
	Description() string
	Parameters() map[string]any
	Execute(params map[string]any) (ToolResult, error)
}

// ToolResult represents the result of a tool execution
type ToolResult struct {
	Title    string
	Output   string
	Metadata map[string]any
	Error    string
}

// Registry manages available tools
type Registry struct {
	tools map[string]Tool
}

// NewRegistry creates a new tool registry
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register registers a tool
func (r *Registry) Register(tool Tool) {
	r.tools[tool.Name()] = tool
}

// Get returns a tool by name
func (r *Registry) Get(name string) (Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

// List returns all registered tools
func (r *Registry) List() []Tool {
	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}
