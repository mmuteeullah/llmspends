package main

import "strings"

// Pricing per 1M tokens
type ModelPricing struct {
	Input       float64
	Output      float64
	CacheRead   float64
	CacheWrite  float64
	Provider    string
	DisplayName string
}

var pricingMap = map[string]ModelPricing{
	// Claude
	"claude-opus-4-6": {
		Input: 15.0, Output: 75.0, CacheRead: 1.50, CacheWrite: 3.75,
		Provider: "claude", DisplayName: "Opus 4.6",
	},
	"claude-opus-4-20250415": {
		Input: 15.0, Output: 75.0, CacheRead: 1.50, CacheWrite: 3.75,
		Provider: "claude", DisplayName: "Opus 4",
	},
	"claude-sonnet-4-6": {
		Input: 3.0, Output: 15.0, CacheRead: 0.30, CacheWrite: 0.75,
		Provider: "claude", DisplayName: "Sonnet 4.6",
	},
	"claude-sonnet-4-20250514": {
		Input: 3.0, Output: 15.0, CacheRead: 0.30, CacheWrite: 0.75,
		Provider: "claude", DisplayName: "Sonnet 4",
	},
	"claude-sonnet-4-5-20250514": {
		Input: 3.0, Output: 15.0, CacheRead: 0.30, CacheWrite: 0.75,
		Provider: "claude", DisplayName: "Sonnet 4.5",
	},
	"claude-haiku-4-5-20251001": {
		Input: 0.80, Output: 4.0, CacheRead: 0.08, CacheWrite: 0.20,
		Provider: "claude", DisplayName: "Haiku 4.5",
	},
	"claude-opus-4-5-20251101": {
		Input: 15.0, Output: 75.0, CacheRead: 1.50, CacheWrite: 3.75,
		Provider: "claude", DisplayName: "Opus 4.5",
	},
	"claude-sonnet-4-5-20250929": {
		Input: 3.0, Output: 15.0, CacheRead: 0.30, CacheWrite: 0.75,
		Provider: "claude", DisplayName: "Sonnet 4.5",
	},
	// OpenAI
	"gpt-4o": {
		Input: 2.50, Output: 10.0, CacheRead: 1.25, CacheWrite: 2.50,
		Provider: "openai", DisplayName: "GPT-4o",
	},
	"gpt-4o-mini": {
		Input: 0.15, Output: 0.60, CacheRead: 0.075, CacheWrite: 0.15,
		Provider: "openai", DisplayName: "GPT-4o Mini",
	},
	"o3": {
		Input: 2.0, Output: 8.0, CacheRead: 1.0, CacheWrite: 2.0,
		Provider: "openai", DisplayName: "o3",
	},
	"o3-mini": {
		Input: 1.10, Output: 4.40, CacheRead: 0.55, CacheWrite: 1.10,
		Provider: "openai", DisplayName: "o3-mini",
	},
	"o4-mini": {
		Input: 1.10, Output: 4.40, CacheRead: 0.55, CacheWrite: 1.10,
		Provider: "openai", DisplayName: "o4-mini",
	},
	// Google
	"gemini-2.5-pro": {
		Input: 1.25, Output: 10.0, CacheRead: 0.315, CacheWrite: 1.25,
		Provider: "google", DisplayName: "Gemini 2.5 Pro",
	},
	"gemini-2.5-flash": {
		Input: 0.15, Output: 0.60, CacheRead: 0.0375, CacheWrite: 0.15,
		Provider: "google", DisplayName: "Gemini 2.5 Flash",
	},
}

func getPricing(model string) ModelPricing {
	if p, ok := pricingMap[model]; ok {
		return p
	}
	// Fuzzy match by provider prefix
	lower := strings.ToLower(model)
	// Claude models
	if strings.Contains(lower, "opus") {
		return ModelPricing{Input: 15.0, Output: 75.0, CacheRead: 1.50, CacheWrite: 3.75, Provider: "claude", DisplayName: model}
	}
	if strings.Contains(lower, "haiku") {
		return ModelPricing{Input: 0.80, Output: 4.0, CacheRead: 0.08, CacheWrite: 0.20, Provider: "claude", DisplayName: model}
	}
	if strings.HasPrefix(lower, "claude") {
		return ModelPricing{Input: 3.0, Output: 15.0, CacheRead: 0.30, CacheWrite: 0.75, Provider: "claude", DisplayName: model}
	}
	// OpenAI models
	if strings.HasPrefix(lower, "gpt-") || strings.HasPrefix(lower, "o1") || strings.HasPrefix(lower, "o3") || strings.HasPrefix(lower, "o4") {
		return ModelPricing{Input: 2.50, Output: 10.0, CacheRead: 1.25, CacheWrite: 2.50, Provider: "openai", DisplayName: model}
	}
	// Google models
	if strings.HasPrefix(lower, "gemini") {
		return ModelPricing{Input: 1.25, Output: 10.0, CacheRead: 0.315, CacheWrite: 1.25, Provider: "google", DisplayName: model}
	}
	// Default to sonnet pricing
	return ModelPricing{Input: 3.0, Output: 15.0, CacheRead: 0.30, CacheWrite: 0.75, Provider: "unknown", DisplayName: model}
}

func getDisplayName(model string) string {
	if p, ok := pricingMap[model]; ok {
		return p.DisplayName
	}
	return model
}

func getProvider(model string) string {
	if p, ok := pricingMap[model]; ok {
		return p.Provider
	}
	lower := strings.ToLower(model)
	if strings.HasPrefix(lower, "claude") || strings.Contains(lower, "opus") || strings.Contains(lower, "sonnet") || strings.Contains(lower, "haiku") {
		return "claude"
	}
	if strings.HasPrefix(lower, "gpt-") || strings.HasPrefix(lower, "o1") || strings.HasPrefix(lower, "o3") || strings.HasPrefix(lower, "o4") {
		return "openai"
	}
	if strings.HasPrefix(lower, "gemini") {
		return "google"
	}
	return "unknown"
}

func calculateCost(input, output, cacheRead, cacheWrite int64, model string) float64 {
	p := getPricing(model)
	cost := float64(input)/1e6*p.Input +
		float64(output)/1e6*p.Output +
		float64(cacheRead)/1e6*p.CacheRead +
		float64(cacheWrite)/1e6*p.CacheWrite
	return cost
}
