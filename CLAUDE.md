# claudespends (llmspends)

LLM API cost tracker + analytics dashboard. Scans Claude Code logs, calculates spending.

## Tech Stack
Go 1.22 / stdlib HTTP server / Vanilla JS + Chart.js / embedded static files

## How to Run
```bash
go build -o llmspends && ./llmspends -port 8080
```

## File Map
```
main.go          # Server startup, CLI flags, auto-open browser
handlers.go      # HTTP handlers (/api/data, /api/refresh)
models.go        # 13 data structs (TokenSummary, ProjectData, etc.)
pricing.go       # Pricing tables for 14 models (Claude, OpenAI, Google)
aggregate.go     # Core aggregation (768 lines) — parallel JSONL parsing
providers/
├── provider.go  # ProviderParser interface + Registry
├── claude.go    # Claude Code JSONL parser (4MB buffer)
└── codex.go     # Codex stub (not implemented)
static/
└── index.html   # Single-page dashboard (35KB, dark/light theme)
```

## Conventions
- Zero external Go dependencies — pure stdlib
- Static files embedded via `embed.FS`
- Parallel file discovery using `NumCPU` workers
- Deduplication by RequestID
- Cost calc uses hard-coded per-model rates in `pricing.go`
- Use gopls LSP for navigation (Go project)

## Kernel context (knowledge / decisions / status)

Briefing imported; read full note on demand.

@/Users/b0lt/kernel/claudespends/CLAUDE.md

Full detail (read when needed): `~/kernel/claudespends/claudespends.md`.
