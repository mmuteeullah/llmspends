package providers

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ClaudeProvider parses Claude Code JSONL logs.
type ClaudeProvider struct{}

func (c *ClaudeProvider) Info() Provider {
	return Provider{
		Name:     "Claude Code",
		ID:       "claude",
		BaseDirs: []string{".claude/projects"},
	}
}

func (c *ClaudeProvider) Discover(dirs []string) ([]string, error) {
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

func (c *ClaudeProvider) ParseFile(path string) ([]ParsedMessage, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	buf := make([]byte, 4*1024*1024)
	scanner.Buffer(buf, 4*1024*1024)

	var messages []ParsedMessage

	for scanner.Scan() {
		line := scanner.Bytes()

		if !containsTypeMarker(line) {
			continue
		}

		var jl jsonlLine
		if err := json.Unmarshal(line, &jl); err != nil {
			continue
		}

		if jl.Type != "user" && jl.Type != "assistant" {
			continue
		}

		if jl.Message == nil {
			continue
		}

		var msg messagePayload
		if err := json.Unmarshal(jl.Message, &msg); err != nil {
			continue
		}

		ts, _ := time.Parse(time.RFC3339Nano, jl.Timestamp)

		pm := ParsedMessage{
			SessionID: jl.SessionID,
			CWD:       jl.CWD,
			RequestID: jl.RequestID,
			Timestamp: ts,
			Model:     msg.Model,
			MsgType:   jl.Type,
			IsMeta:    jl.IsMeta,
		}

		if msg.Usage != nil {
			pm.Input = msg.Usage.InputTokens
			pm.Output = msg.Usage.OutputTokens
			pm.CacheRead = msg.Usage.CacheReadInputTokens
			pm.CacheWrite = msg.Usage.CacheCreationInputTokens
		}

		if msg.Content != nil {
			var blocks []contentBlock
			if err := json.Unmarshal(msg.Content, &blocks); err == nil {
				for _, b := range blocks {
					if b.Type == "tool_use" && b.Name != "" {
						pm.Tools = append(pm.Tools, b.Name)
					}
					if b.Type == "text" && b.Text != "" && pm.TextPreview == "" {
						preview := b.Text
						if len(preview) > 300 {
							preview = preview[:300]
						}
						pm.TextPreview = strings.TrimSpace(preview)
					}
				}
			} else {
				var text string
				if err := json.Unmarshal(msg.Content, &text); err == nil && text != "" {
					if !strings.HasPrefix(text, "<local-command") && !strings.HasPrefix(text, "<command-name") {
						preview := text
						if len(preview) > 300 {
							preview = preview[:300]
						}
						pm.TextPreview = strings.TrimSpace(preview)
					}
				}
			}
		}

		messages = append(messages, pm)
	}

	return messages, nil
}

// Raw JSONL line structures for Claude Code logs
type jsonlLine struct {
	Type      string          `json:"type"`
	SessionID string          `json:"sessionId"`
	CWD       string          `json:"cwd"`
	RequestID string          `json:"requestId"`
	Timestamp string          `json:"timestamp"`
	Message   json.RawMessage `json:"message"`
	IsMeta    bool            `json:"isMeta"`
}

type messagePayload struct {
	Role    string          `json:"role"`
	Model   string          `json:"model"`
	Content json.RawMessage `json:"content"`
	Usage   *usageData      `json:"usage"`
}

type usageData struct {
	InputTokens              int64 `json:"input_tokens"`
	OutputTokens             int64 `json:"output_tokens"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
}

type contentBlock struct {
	Type  string          `json:"type"`
	Text  string          `json:"text"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

func containsTypeMarker(line []byte) bool {
	return strings.Contains(string(line), `"type":"user"`) ||
		strings.Contains(string(line), `"type":"assistant"`)
}
