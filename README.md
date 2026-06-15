# llmspends

Local LLM spend analytics dashboard. Scans log files from AI coding tools (Claude Code, Codex CLI) and shows cost, token usage, and session breakdowns in a browser dashboard.

Zero external dependencies. Single binary. Works offline.

![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue)

## Features

- **Multi-provider** — Claude Code (JSONL logs), OpenAI Codex CLI (planned)
- **Cost tracking** — per-model pricing for 14+ models (Claude, GPT-4o, o3, Gemini)
- **Cache analytics** — hit ratio, estimated savings from prompt caching
- **Project breakdown** — cost and token usage per project directory
- **Session drilldown** — individual queries, tools used, prompt previews
- **Daily usage chart** — spending over time with input/output split
- **Model breakdown** — donut chart of spend by model
- **Top prompts** — most expensive queries ranked by cost
- **Insights engine** — automated warnings and tips based on usage patterns
- **Dark/light theme** — system-aware with manual toggle
- **Auto-refresh** — reload data without restarting the server
- **Parallel parsing** — uses all CPU cores for fast log scanning

## Quick Start

### Prerequisites

- Go 1.22+
- An LLM coding tool with local logs (e.g., Claude Code stores logs in `~/.claude/projects/`)

### Build & Run

```bash
git clone https://github.com/yourusername/llmspends.git
cd llmspends
go build -o llmspends .
./llmspends
```

This builds a single binary, starts the server on port 8080, and opens the dashboard in your browser.

### Install with `go install`

```bash
go install github.com/yourusername/llmspends@latest
llmspends
```

## Usage

```
llmspends [flags]
```

| Flag | Default | Description |
|------|---------|-------------|
| `-port` | `8080` | HTTP server port |
| `-dir` | auto-detect | Path to scan for LLM logs |
| `-no-browser` | `false` | Don't open browser automatically |

### Examples

```bash
# Default — auto-detects ~/.claude/projects/ and ~/.codex/
./llmspends

# Custom port
./llmspends -port 3000

# Scan a specific directory
./llmspends -dir /path/to/logs

# Headless (no browser auto-open)
./llmspends -no-browser
```

## How It Works

1. **Discovery** — scans provider directories for log files (JSONL for Claude Code)
2. **Parsing** — parallel workers parse log files, extracting token counts, models, tools, and timestamps
3. **Deduplication** — removes duplicate entries by RequestID
4. **Aggregation** — groups data by project, session, model, and day
5. **Cost calculation** — applies per-model pricing rates (per 1M tokens)
6. **Serving** — embedded SPA served from a single binary, data via JSON API

### API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/` | GET | Dashboard SPA |
| `/api/data` | GET | All aggregated data as JSON |
| `/api/refresh` | POST | Re-scan logs and refresh data |

## Supported Models & Pricing

Pricing is per 1M tokens. Cache rates apply to prompt caching.

| Model | Input | Output | Cache Read | Cache Write | Provider |
|-------|-------|--------|------------|-------------|----------|
| Opus 4.6 | $15.00 | $75.00 | $1.50 | $3.75 | Claude |
| Sonnet 4.6 | $3.00 | $15.00 | $0.30 | $0.75 | Claude |
| Haiku 4.5 | $0.80 | $4.00 | $0.08 | $0.20 | Claude |
| GPT-4o | $2.50 | $10.00 | $1.25 | $2.50 | OpenAI |
| GPT-4o Mini | $0.15 | $0.60 | $0.075 | $0.15 | OpenAI |
| o3 | $2.00 | $8.00 | $1.00 | $2.00 | OpenAI |
| Gemini 2.5 Pro | $1.25 | $10.00 | $0.315 | $0.625 | Google |

See [`pricing.go`](pricing.go) for the full list.

## Project Structure

```
├── main.go            # Server startup, CLI flags, auto-open browser
├── handlers.go        # HTTP handlers (/api/data, /api/refresh)
├── models.go          # Data structs (DashboardData, SessionData, etc.)
├── pricing.go         # Per-model pricing tables (Claude, OpenAI, Google)
├── aggregate.go       # Core aggregation — parallel JSONL parsing, insights
├── providers/
│   ├── provider.go    # ProviderParser interface + Registry
│   ├── claude.go      # Claude Code JSONL parser
│   └── codex.go       # Codex CLI parser (stub)
├── static/
│   └── index.html     # Single-page dashboard (Chart.js, dark/light theme)
└── go.mod
```

## Adding a Provider

Implement the `ProviderParser` interface:

```go
type ProviderParser interface {
    Info() Provider
    Discover(dirs []string) ([]string, error)
    ParseFile(path string) ([]ParsedMessage, error)
}
```

Register it in `providers/provider.go`:

```go
func DefaultRegistry() *Registry {
    r := NewRegistry()
    r.Register(&ClaudeProvider{})
    r.Register(&YourProvider{})
    return r
}
```

## License

MIT
