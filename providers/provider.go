package providers

import "time"

// Provider describes an LLM tool that stores local usage data.
type Provider struct {
	Name     string   // "Claude Code", "Codex CLI"
	ID       string   // "claude", "codex"
	BaseDirs []string // default scan directories
}

// ParsedMessage is the common intermediate format all providers produce.
type ParsedMessage struct {
	SessionID   string
	CWD         string
	RequestID   string
	Timestamp   time.Time
	Model       string
	MsgType     string // "user" or "assistant"
	Input       int64
	Output      int64
	CacheRead   int64
	CacheWrite  int64
	Tools       []string
	TextPreview string
	IsMeta      bool
}

// ProviderParser is the interface each provider implements.
type ProviderParser interface {
	Info() Provider
	Discover(dirs []string) ([]string, error)
	ParseFile(path string) ([]ParsedMessage, error)
}

// Registry holds all registered providers.
type Registry struct {
	providers []ProviderParser
}

// NewRegistry creates an empty provider registry.
func NewRegistry() *Registry {
	return &Registry{}
}

// Register adds a provider to the registry.
func (r *Registry) Register(p ProviderParser) {
	r.providers = append(r.providers, p)
}

// All returns all registered providers.
func (r *Registry) All() []ProviderParser {
	return r.providers
}

// DefaultRegistry returns a registry with all built-in providers.
func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(&ClaudeProvider{})
	r.Register(&CodexProvider{})
	return r
}
