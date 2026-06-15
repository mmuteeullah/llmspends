package main

import "time"

// Top-level response
type DashboardData struct {
	Summary         TokenSummary       `json:"summary"`
	Projects        []ProjectData      `json:"projects"`
	ModelBreakdown  []ModelBreakdown   `json:"model_breakdown"`
	DailyUsage      []DailyUsage       `json:"daily_usage"`
	ToolUsage       []ToolBreakdown    `json:"tool_usage"`
	CacheEfficiency CacheEfficiency    `json:"cache_efficiency"`
	TopPrompts      []ExpensivePrompt  `json:"top_prompts"`
	Insights        []Insight          `json:"insights"`
	ParseTimeMs     int64              `json:"parse_time_ms"`
	FileCount       int                `json:"file_count"`
}

type TokenSummary struct {
	InputTokens         int64   `json:"input_tokens"`
	OutputTokens        int64   `json:"output_tokens"`
	CacheReadTokens     int64   `json:"cache_read_tokens"`
	CacheCreationTokens int64   `json:"cache_creation_tokens"`
	TotalTokens         int64   `json:"total_tokens"`
	EstimatedCostUSD    float64 `json:"estimated_cost_usd"`
	SessionCount        int     `json:"session_count"`
	ProjectCount        int     `json:"project_count"`
}

type ProjectData struct {
	Path           string            `json:"path"`
	Name           string            `json:"name"`
	Tokens         TokenSummary      `json:"tokens"`
	Sessions       []SessionData     `json:"sessions"`
	ModelBreakdown []ModelBreakdown  `json:"model_breakdown"`
	ToolBreakdown  []ToolBreakdown   `json:"tool_breakdown"`
	DailyUsage     []DailyUsage      `json:"daily_usage"`
	TopPrompts     []ExpensivePrompt `json:"top_prompts"`
}

type SessionData struct {
	ID            string         `json:"id"`
	StartTime     time.Time      `json:"start_time"`
	EndTime       time.Time      `json:"end_time"`
	Date          string         `json:"date"`
	PromptPreview string         `json:"prompt_preview"`
	MessageCount  int            `json:"message_count"`
	QueryCount    int            `json:"query_count"`
	InputTokens   int64          `json:"input_tokens"`
	OutputTokens  int64          `json:"output_tokens"`
	TotalTokens   int64          `json:"total_tokens"`
	CostUSD       float64        `json:"cost_usd"`
	Models        []string       `json:"models"`
	PrimaryModel  string         `json:"primary_model"`
	Project       string         `json:"project"`
	Queries       []QueryDetail  `json:"queries"`
}

type QueryDetail struct {
	UserPrompt   string   `json:"user_prompt,omitempty"`
	Timestamp    string   `json:"timestamp"`
	Model        string   `json:"model"`
	InputTokens  int64    `json:"input_tokens"`
	OutputTokens int64    `json:"output_tokens"`
	TotalTokens  int64    `json:"total_tokens"`
	CostUSD      float64  `json:"cost_usd"`
	Tools        []string `json:"tools,omitempty"`
}

type ExpensivePrompt struct {
	Prompt        string         `json:"prompt"`
	InputTokens   int64          `json:"input_tokens"`
	OutputTokens  int64          `json:"output_tokens"`
	TotalTokens   int64          `json:"total_tokens"`
	CostUSD       float64        `json:"cost_usd"`
	Date          string         `json:"date"`
	SessionID     string         `json:"session_id"`
	Model         string         `json:"model"`
	ToolCounts    map[string]int `json:"tool_counts,omitempty"`
	Continuations int            `json:"continuations"`
}

type Insight struct {
	ID          string `json:"id"`
	Type        string `json:"type"` // warning, info, neutral
	Title       string `json:"title"`
	Description string `json:"description"`
	Action      string `json:"action,omitempty"`
}

type ModelBreakdown struct {
	Model        string  `json:"model"`
	DisplayName  string  `json:"display_name"`
	Provider     string  `json:"provider"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CacheRead    int64   `json:"cache_read"`
	CacheWrite   int64   `json:"cache_write"`
	TotalTokens  int64   `json:"total_tokens"`
	CostUSD      float64 `json:"cost_usd"`
	RequestCount int     `json:"request_count"`
}

type ToolBreakdown struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type DailyUsage struct {
	Date         string  `json:"date"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CostUSD      float64 `json:"cost_usd"`
	RequestCount int     `json:"request_count"`
}

type CacheEfficiency struct {
	CacheReads    int64   `json:"cache_reads"`
	CacheWrites   int64   `json:"cache_writes"`
	HitRatio      float64 `json:"hit_ratio"`
	EstSavingsUSD float64 `json:"est_savings_usd"`
}
