package providers

import (
	"os"
	"path/filepath"
	"strings"
)

// CodexProvider is a stub for OpenAI Codex CLI log parsing.
// Codex CLI stores session data in ~/.codex/ as JSONL files.
type CodexProvider struct{}

func (c *CodexProvider) Info() Provider {
	return Provider{
		Name:     "Codex CLI",
		ID:       "codex",
		BaseDirs: []string{".codex"},
	}
}

func (c *CodexProvider) Discover(dirs []string) ([]string, error) {
	var files []string
	for _, baseDir := range dirs {
		err := filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if !info.IsDir() && strings.HasSuffix(path, ".jsonl") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return files, err
		}
	}
	return files, nil
}

func (c *CodexProvider) ParseFile(path string) ([]ParsedMessage, error) {
	// TODO: Implement Codex CLI JSONL parsing once format is confirmed
	return nil, nil
}
