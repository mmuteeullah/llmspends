package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"llmspends/providers"
)

func parseAllFiles(scanDirs []string, registry *providers.Registry) (*DashboardData, error) {
	start := time.Now()

	// Discover files from all providers
	var allFiles []struct {
		path     string
		provider providers.ProviderParser
	}

	for _, p := range registry.All() {
		files, err := p.Discover(scanDirs)
		if err != nil {
			continue
		}
		for _, f := range files {
			allFiles = append(allFiles, struct {
				path     string
				provider providers.ProviderParser
			}{f, p})
		}
	}

	numWorkers := runtime.NumCPU()
	if numWorkers > len(allFiles) {
		numWorkers = len(allFiles)
	}
	if numWorkers == 0 {
		return emptyDashboard(0, time.Since(start)), nil
	}

	type fileEntry struct {
		path     string
		provider providers.ProviderParser
	}
	fileCh := make(chan fileEntry, len(allFiles))
	for _, f := range allFiles {
		fileCh <- fileEntry{f.path, f.provider}
	}
	close(fileCh)

	var mu sync.Mutex
	var allMessages []providers.ParsedMessage

	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for fe := range fileCh {
				msgs, err := fe.provider.ParseFile(fe.path)
				if err != nil || len(msgs) == 0 {
					continue
				}
				mu.Lock()
				allMessages = append(allMessages, msgs...)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	deduped := deduplicateMessages(allMessages)
	data := aggregate(deduped, len(allFiles), time.Since(start))
	return data, nil
}

func deduplicateMessages(msgs []providers.ParsedMessage) []providers.ParsedMessage {
	bestByReq := make(map[string]int)
	var result []providers.ParsedMessage

	for _, m := range msgs {
		if m.MsgType == "user" {
			result = append(result, m)
			continue
		}

		if m.RequestID == "" {
			result = append(result, m)
			continue
		}

		if idx, exists := bestByReq[m.RequestID]; exists {
			if m.Output > result[idx].Output {
				result[idx] = m
			}
		} else {
			bestByReq[m.RequestID] = len(result)
			result = append(result, m)
		}
	}

	return result
}

func aggregate(msgs []providers.ParsedMessage, fileCount int, parseTime time.Duration) *DashboardData {
	if len(msgs) == 0 {
		return emptyDashboard(fileCount, parseTime)
	}

	projectMsgs := make(map[string][]providers.ParsedMessage)
	modelAgg := make(map[string]*ModelBreakdown)
	dailyAgg := make(map[string]*DailyUsage)
	toolAgg := make(map[string]int)
	allSessions := make(map[string]bool)
	sessionCWD := make(map[string]string)

	var totalSummary TokenSummary

	for _, m := range msgs {
		proj := m.CWD
		if proj == "" {
			proj = "unknown"
		}
		projectMsgs[proj] = append(projectMsgs[proj], m)

		if m.SessionID != "" {
			allSessions[m.SessionID] = true
			if _, ok := sessionCWD[m.SessionID]; !ok {
				sessionCWD[m.SessionID] = proj
			}
		}

		if m.MsgType == "assistant" && m.Model != "" && m.Model != "<synthetic>" {
			cost := calculateCost(m.Input, m.Output, m.CacheRead, m.CacheWrite, m.Model)

			totalSummary.InputTokens += m.Input
			totalSummary.OutputTokens += m.Output
			totalSummary.CacheReadTokens += m.CacheRead
			totalSummary.CacheCreationTokens += m.CacheWrite
			totalSummary.EstimatedCostUSD += cost

			mb, ok := modelAgg[m.Model]
			if !ok {
				mb = &ModelBreakdown{Model: m.Model, DisplayName: getDisplayName(m.Model), Provider: getProvider(m.Model)}
				modelAgg[m.Model] = mb
			}
			mb.InputTokens += m.Input
			mb.OutputTokens += m.Output
			mb.CacheRead += m.CacheRead
			mb.CacheWrite += m.CacheWrite
			mb.CostUSD += cost
			mb.RequestCount++

			day := m.Timestamp.Format("2006-01-02")
			if day != "0001-01-01" {
				du, ok := dailyAgg[day]
				if !ok {
					du = &DailyUsage{Date: day}
					dailyAgg[day] = du
				}
				du.InputTokens += m.Input
				du.OutputTokens += m.Output
				du.CostUSD += cost
				du.RequestCount++
			}

			for _, t := range m.Tools {
				toolAgg[t]++
			}
		}
	}

	totalSummary.TotalTokens = totalSummary.InputTokens + totalSummary.OutputTokens +
		totalSummary.CacheReadTokens + totalSummary.CacheCreationTokens
	totalSummary.SessionCount = len(allSessions)
	totalSummary.ProjectCount = len(projectMsgs)

	var projects []ProjectData
	var allExpensivePrompts []ExpensivePrompt
	var allSessionData []SessionData

	for proj, pmsgs := range projectMsgs {
		pd := buildProjectData(proj, pmsgs)
		projects = append(projects, pd)
		allExpensivePrompts = append(allExpensivePrompts, pd.TopPrompts...)
		allSessionData = append(allSessionData, pd.Sessions...)
	}
	sort.Slice(projects, func(i, j int) bool {
		return projects[i].Tokens.EstimatedCostUSD > projects[j].Tokens.EstimatedCostUSD
	})

	sort.Slice(allExpensivePrompts, func(i, j int) bool {
		return allExpensivePrompts[i].CostUSD > allExpensivePrompts[j].CostUSD
	})
	if len(allExpensivePrompts) > 20 {
		allExpensivePrompts = allExpensivePrompts[:20]
	}

	var modelBreakdowns []ModelBreakdown
	for _, mb := range modelAgg {
		mb.TotalTokens = mb.InputTokens + mb.OutputTokens + mb.CacheRead + mb.CacheWrite
		modelBreakdowns = append(modelBreakdowns, *mb)
	}
	sort.Slice(modelBreakdowns, func(i, j int) bool {
		return modelBreakdowns[i].CostUSD > modelBreakdowns[j].CostUSD
	})

	var dailyUsages []DailyUsage
	for _, du := range dailyAgg {
		dailyUsages = append(dailyUsages, *du)
	}
	sort.Slice(dailyUsages, func(i, j int) bool {
		return dailyUsages[i].Date < dailyUsages[j].Date
	})

	var toolUsages []ToolBreakdown
	for name, count := range toolAgg {
		toolUsages = append(toolUsages, ToolBreakdown{Name: name, Count: count})
	}
	sort.Slice(toolUsages, func(i, j int) bool {
		return toolUsages[i].Count > toolUsages[j].Count
	})

	cache := CacheEfficiency{
		CacheReads:  totalSummary.CacheReadTokens,
		CacheWrites: totalSummary.CacheCreationTokens,
	}
	totalCacheOps := cache.CacheReads + cache.CacheWrites
	if totalCacheOps > 0 {
		cache.HitRatio = float64(cache.CacheReads) / float64(totalCacheOps)
	}
	if cache.CacheReads > 0 {
		var totalInputCost, totalCacheReadCost float64
		for _, mb := range modelBreakdowns {
			p := getPricing(mb.Model)
			totalInputCost += float64(mb.CacheRead) / 1e6 * p.Input
			totalCacheReadCost += float64(mb.CacheRead) / 1e6 * p.CacheRead
		}
		cache.EstSavingsUSD = totalInputCost - totalCacheReadCost
	}

	insights := generateInsights(allSessionData, allExpensivePrompts, totalSummary, dailyUsages)

	return &DashboardData{
		Summary:         totalSummary,
		Projects:        projects,
		ModelBreakdown:  modelBreakdowns,
		DailyUsage:      dailyUsages,
		ToolUsage:       toolUsages,
		CacheEfficiency: cache,
		TopPrompts:      allExpensivePrompts,
		Insights:        insights,
		ParseTimeMs:     parseTime.Milliseconds(),
		FileCount:       fileCount,
	}
}

func buildProjectData(projPath string, msgs []providers.ParsedMessage) ProjectData {
	name := filepath.Base(projPath)
	if name == "." || name == "" {
		name = projPath
	}

	pd := ProjectData{
		Path: projPath,
		Name: name,
	}

	sessionMsgs := make(map[string][]providers.ParsedMessage)
	modelAgg := make(map[string]*ModelBreakdown)
	toolAgg := make(map[string]int)
	dailyAgg := make(map[string]*DailyUsage)

	for _, m := range msgs {
		if m.SessionID != "" {
			sessionMsgs[m.SessionID] = append(sessionMsgs[m.SessionID], m)
		}
		if m.MsgType == "assistant" && m.Model != "" && m.Model != "<synthetic>" {
			cost := calculateCost(m.Input, m.Output, m.CacheRead, m.CacheWrite, m.Model)
			pd.Tokens.InputTokens += m.Input
			pd.Tokens.OutputTokens += m.Output
			pd.Tokens.CacheReadTokens += m.CacheRead
			pd.Tokens.CacheCreationTokens += m.CacheWrite
			pd.Tokens.EstimatedCostUSD += cost

			mb, ok := modelAgg[m.Model]
			if !ok {
				mb = &ModelBreakdown{Model: m.Model, DisplayName: getDisplayName(m.Model), Provider: getProvider(m.Model)}
				modelAgg[m.Model] = mb
			}
			mb.InputTokens += m.Input
			mb.OutputTokens += m.Output
			mb.CacheRead += m.CacheRead
			mb.CacheWrite += m.CacheWrite
			mb.CostUSD += cost
			mb.RequestCount++

			for _, t := range m.Tools {
				toolAgg[t]++
			}

			day := m.Timestamp.Format("2006-01-02")
			if day != "0001-01-01" {
				du, ok := dailyAgg[day]
				if !ok {
					du = &DailyUsage{Date: day}
					dailyAgg[day] = du
				}
				du.InputTokens += m.Input
				du.OutputTokens += m.Output
				du.CostUSD += cost
				du.RequestCount++
			}
		}
	}

	pd.Tokens.TotalTokens = pd.Tokens.InputTokens + pd.Tokens.OutputTokens +
		pd.Tokens.CacheReadTokens + pd.Tokens.CacheCreationTokens
	pd.Tokens.SessionCount = len(sessionMsgs)

	var allPrompts []ExpensivePrompt
	for sid, smsgs := range sessionMsgs {
		sd := buildSessionData(sid, smsgs, name)
		pd.Sessions = append(pd.Sessions, sd)
		prompts := buildExpensivePrompts(sd)
		allPrompts = append(allPrompts, prompts...)
	}
	sort.Slice(pd.Sessions, func(i, j int) bool {
		return pd.Sessions[i].StartTime.After(pd.Sessions[j].StartTime)
	})

	sort.Slice(allPrompts, func(i, j int) bool {
		return allPrompts[i].CostUSD > allPrompts[j].CostUSD
	})
	if len(allPrompts) > 10 {
		allPrompts = allPrompts[:10]
	}
	pd.TopPrompts = allPrompts

	for _, mb := range modelAgg {
		mb.TotalTokens = mb.InputTokens + mb.OutputTokens + mb.CacheRead + mb.CacheWrite
		pd.ModelBreakdown = append(pd.ModelBreakdown, *mb)
	}
	sort.Slice(pd.ModelBreakdown, func(i, j int) bool {
		return pd.ModelBreakdown[i].CostUSD > pd.ModelBreakdown[j].CostUSD
	})

	for name, count := range toolAgg {
		pd.ToolBreakdown = append(pd.ToolBreakdown, ToolBreakdown{Name: name, Count: count})
	}
	sort.Slice(pd.ToolBreakdown, func(i, j int) bool {
		return pd.ToolBreakdown[i].Count > pd.ToolBreakdown[j].Count
	})

	for _, du := range dailyAgg {
		pd.DailyUsage = append(pd.DailyUsage, *du)
	}
	sort.Slice(pd.DailyUsage, func(i, j int) bool {
		return pd.DailyUsage[i].Date < pd.DailyUsage[j].Date
	})

	return pd
}

func buildSessionData(sessionID string, msgs []providers.ParsedMessage, projectName string) SessionData {
	sd := SessionData{ID: sessionID, Project: projectName}
	modelsMap := make(map[string]int)
	var pendingUserMsg string

	sort.Slice(msgs, func(i, j int) bool {
		return msgs[i].Timestamp.Before(msgs[j].Timestamp)
	})

	for _, m := range msgs {
		if sd.StartTime.IsZero() || (!m.Timestamp.IsZero() && m.Timestamp.Before(sd.StartTime)) {
			sd.StartTime = m.Timestamp
		}
		if m.Timestamp.After(sd.EndTime) {
			sd.EndTime = m.Timestamp
		}
		sd.MessageCount++

		if m.MsgType == "user" && !m.IsMeta {
			if m.TextPreview != "" {
				pendingUserMsg = m.TextPreview
				if sd.PromptPreview == "" {
					sd.PromptPreview = m.TextPreview
				}
			}
		}

		if m.MsgType == "assistant" && m.Model != "" && m.Model != "<synthetic>" {
			cost := calculateCost(m.Input, m.Output, m.CacheRead, m.CacheWrite, m.Model)
			sd.InputTokens += m.Input
			sd.OutputTokens += m.Output
			sd.CostUSD += cost
			modelsMap[m.Model]++

			qd := QueryDetail{
				UserPrompt:   pendingUserMsg,
				Timestamp:    m.Timestamp.Format(time.RFC3339),
				Model:        getDisplayName(m.Model),
				InputTokens:  m.Input,
				OutputTokens: m.Output,
				TotalTokens:  m.Input + m.Output,
				CostUSD:      cost,
				Tools:        m.Tools,
			}
			sd.Queries = append(sd.Queries, qd)
			sd.QueryCount++
			pendingUserMsg = ""
		}
	}

	sd.TotalTokens = sd.InputTokens + sd.OutputTokens
	if !sd.StartTime.IsZero() {
		sd.Date = sd.StartTime.Format("2006-01-02")
	}

	var maxCount int
	for model, count := range modelsMap {
		sd.Models = append(sd.Models, getDisplayName(model))
		if count > maxCount {
			maxCount = count
			sd.PrimaryModel = getDisplayName(model)
		}
	}
	sort.Strings(sd.Models)

	return sd
}

func buildExpensivePrompts(sd SessionData) []ExpensivePrompt {
	var prompts []ExpensivePrompt
	var current *ExpensivePrompt

	for _, q := range sd.Queries {
		if q.UserPrompt != "" {
			if current != nil && current.CostUSD > 0 {
				prompts = append(prompts, *current)
			}
			current = &ExpensivePrompt{
				Prompt:     q.UserPrompt,
				Date:       sd.Date,
				SessionID:  sd.ID,
				Model:      q.Model,
				ToolCounts: make(map[string]int),
			}
		}
		if current != nil {
			current.InputTokens += q.InputTokens
			current.OutputTokens += q.OutputTokens
			current.TotalTokens += q.TotalTokens
			current.CostUSD += q.CostUSD
			for _, t := range q.Tools {
				current.ToolCounts[t]++
			}
			if q.UserPrompt == "" {
				current.Continuations++
			}
		}
	}
	if current != nil && current.CostUSD > 0 {
		prompts = append(prompts, *current)
	}

	return prompts
}

// ---- Insights Engine ----

func generateInsights(sessions []SessionData, topPrompts []ExpensivePrompt, totals TokenSummary, daily []DailyUsage) []Insight {
	var insights []Insight

	// 1. Short vague messages costing a lot
	var shortExpensive []ExpensivePrompt
	for _, p := range topPrompts {
		if len(strings.TrimSpace(p.Prompt)) < 30 && p.CostUSD > 0.50 {
			shortExpensive = append(shortExpensive, p)
		}
	}
	if len(shortExpensive) > 0 {
		var totalCost float64
		examples := make(map[string]bool)
		for _, p := range shortExpensive {
			totalCost += p.CostUSD
			if len(examples) < 4 {
				examples[p.Prompt] = true
			}
		}
		var exList []string
		for e := range examples {
			exList = append(exList, `"`+e+`"`)
		}
		insights = append(insights, Insight{
			ID:          "vague-prompts",
			Type:        "warning",
			Title:       fmt.Sprintf("Short, vague messages cost you $%.2f", totalCost),
			Description: fmt.Sprintf("%d times you sent a short message like %s — and each time the AI used significant resources to respond. When you say just \"Yes\" or \"Do it\", it doesn't know exactly what you want, so it tries harder — reading more files, running more tools, making more attempts. Each of those steps re-sends the entire conversation, multiplying the cost.", len(shortExpensive), strings.Join(exList, ", ")),
			Action:      `Be specific. Instead of "Yes", say "Yes, update the login page and run the tests." It gives a clear target, so it finishes faster and costs less.`,
		})
	}

	// 2. Long conversations getting more expensive
	var longSessions []SessionData
	for _, s := range sessions {
		if s.QueryCount > 50 {
			longSessions = append(longSessions, s)
		}
	}
	if len(longSessions) > 0 {
		type growthInfo struct {
			session SessionData
			ratio   float64
		}
		var growthData []growthInfo
		for _, s := range longSessions {
			if len(s.Queries) < 10 {
				continue
			}
			first5Cost := 0.0
			for _, q := range s.Queries[:min(5, len(s.Queries))] {
				first5Cost += q.CostUSD
			}
			first5Avg := first5Cost / float64(min(5, len(s.Queries)))
			last5Cost := 0.0
			lastN := s.Queries[len(s.Queries)-min(5, len(s.Queries)):]
			for _, q := range lastN {
				last5Cost += q.CostUSD
			}
			last5Avg := last5Cost / float64(len(lastN))
			if first5Avg > 0 {
				ratio := last5Avg / first5Avg
				if ratio > 2 {
					growthData = append(growthData, growthInfo{s, ratio})
				}
			}
		}

		if len(growthData) > 0 {
			avgGrowth := 0.0
			for _, g := range growthData {
				avgGrowth += g.ratio
			}
			avgGrowth /= float64(len(growthData))
			sort.Slice(growthData, func(i, j int) bool {
				return growthData[i].ratio > growthData[j].ratio
			})
			worst := growthData[0]
			preview := worst.session.PromptPreview
			if len(preview) > 50 {
				preview = preview[:50]
			}
			insights = append(insights, Insight{
				ID:          "context-growth",
				Type:        "warning",
				Title:       fmt.Sprintf("Messages cost %.1fx more at the end of long conversations", avgGrowth),
				Description: fmt.Sprintf("In %d of your conversations, the messages near the end cost %.1fx more than the ones at the start. Every time you send a message, the AI re-reads the entire conversation from the beginning. So message #5 is cheap, but message #80 is expensive because it's re-reading 79 previous messages plus all the code it wrote. Your worst case (\"%s...\") grew %.1fx more expensive by the end.", len(growthData), avgGrowth, preview, worst.ratio),
				Action:      "Start a fresh conversation when you move to a new task. If you need context from before, paste a short summary in your first message.",
			})
		}
	}

	// 3. Most tokens are re-reading, not writing
	if totals.TotalTokens > 0 {
		outputPct := float64(totals.OutputTokens) / float64(totals.TotalTokens) * 100
		if outputPct < 5 {
			insights = append(insights, Insight{
				ID:          "input-heavy",
				Type:        "info",
				Title:       fmt.Sprintf("Only %.1f%% of tokens are actual AI output — the rest is re-reading context", outputPct),
				Description: fmt.Sprintf("Out of %s total tokens, only %s are from AI writing responses. The other %.1f%% is the AI re-reading your conversation history, files, and context before each response. This means the biggest factor in cost isn't how much the AI writes — it's how long your conversations are.", fmtTokens(totals.TotalTokens), fmtTokens(totals.OutputTokens), 100-outputPct),
				Action:      "Keeping conversations shorter has more impact than asking for shorter answers. A 20-message conversation costs far less than a 200-message one.",
			})
		}
	}

	// 4. Cache savings highlight
	if totals.CacheReadTokens > 0 {
		cacheTotal := totals.CacheReadTokens + totals.CacheCreationTokens
		hitRatio := float64(totals.CacheReadTokens) / float64(cacheTotal) * 100
		if hitRatio > 80 {
			insights = append(insights, Insight{
				ID:          "cache-efficiency",
				Type:        "neutral",
				Title:       fmt.Sprintf("Cache is saving you money — %.0f%% hit ratio", hitRatio),
				Description: fmt.Sprintf("Prompt caching is working well. %s of your %s cache operations were cache reads (hits) vs writes (misses). Cache reads cost 90%% less than full input processing. This is automatic and requires no action from you.", fmtTokens(totals.CacheReadTokens), fmtTokens(cacheTotal)),
			})
		}
	}

	// 5. Day-of-week pattern
	if len(sessions) >= 10 {
		dayMap := make(map[int]struct {
			tokens   int64
			cost     float64
			sessions int
		})
		for _, s := range sessions {
			if s.StartTime.IsZero() {
				continue
			}
			day := int(s.StartTime.Weekday())
			d := dayMap[day]
			d.tokens += s.TotalTokens
			d.cost += s.CostUSD
			d.sessions++
			dayMap[day] = d
		}
		dayNames := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
		type dayInfo struct {
			name    string
			avgCost float64
		}
		var days []dayInfo
		for d, v := range dayMap {
			if v.sessions > 0 {
				days = append(days, dayInfo{dayNames[d], v.cost / float64(v.sessions)})
			}
		}
		if len(days) >= 3 {
			sort.Slice(days, func(i, j int) bool {
				return days[i].avgCost > days[j].avgCost
			})
			busiest := days[0]
			quietest := days[len(days)-1]
			insights = append(insights, Insight{
				ID:          "day-pattern",
				Type:        "neutral",
				Title:       fmt.Sprintf("You spend the most on %ss ($%.2f avg/session)", busiest.name, busiest.avgCost),
				Description: fmt.Sprintf("Your %s conversations average $%.2f each, compared to $%.2f on %ss.", busiest.name, busiest.avgCost, quietest.avgCost, quietest.name),
			})
		}
	}

	// 6. Model mismatch — expensive model for simple tasks
	var expensiveModelSessions []SessionData
	for _, s := range sessions {
		lower := strings.ToLower(s.PrimaryModel)
		if strings.Contains(lower, "opus") || strings.Contains(lower, "gpt-4o") && !strings.Contains(lower, "mini") {
			expensiveModelSessions = append(expensiveModelSessions, s)
		}
	}
	if len(expensiveModelSessions) > 0 {
		var simpleExpensive []SessionData
		for _, s := range expensiveModelSessions {
			if s.QueryCount < 10 && s.CostUSD < 1.0 {
				simpleExpensive = append(simpleExpensive, s)
			}
		}
		if len(simpleExpensive) >= 3 {
			var totalCost float64
			var examples []string
			for i, s := range simpleExpensive {
				totalCost += s.CostUSD
				if i < 3 && s.PromptPreview != "" {
					preview := s.PromptPreview
					if len(preview) > 40 {
						preview = preview[:40]
					}
					examples = append(examples, `"`+preview+`"`)
				}
			}
			insights = append(insights, Insight{
				ID:          "model-mismatch",
				Type:        "warning",
				Title:       fmt.Sprintf("%d simple conversations used expensive models ($%.2f) — cheaper models could've worked", len(simpleExpensive), totalCost),
				Description: fmt.Sprintf("These conversations had fewer than 10 messages on premium models: %s. Premium models are the most capable but also significantly more expensive. For quick questions and small tasks, lighter models would give similar results at a fraction of the cost.", strings.Join(examples, ", ")),
				Action:      `Use a lighter model for simple tasks. Save premium models for complex multi-file changes, architecture decisions, or tricky debugging.`,
			})
		}
	}

	// 7. One project dominates
	if len(sessions) >= 5 {
		projectCost := make(map[string]float64)
		for _, s := range sessions {
			projectCost[s.Project] += s.CostUSD
		}
		type projInfo struct {
			name string
			cost float64
		}
		var sorted []projInfo
		for name, cost := range projectCost {
			sorted = append(sorted, projInfo{name, cost})
		}
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].cost > sorted[j].cost
		})
		if len(sorted) >= 2 && totals.EstimatedCostUSD > 0 {
			pct := sorted[0].cost / totals.EstimatedCostUSD * 100
			if pct >= 50 {
				insights = append(insights, Insight{
					ID:          "project-dominance",
					Type:        "info",
					Title:       fmt.Sprintf("%.0f%% of your spend ($%.2f) went to one project: %s", pct, sorted[0].cost, sorted[0].name),
					Description: fmt.Sprintf("Your \"%s\" project used $%.2f out of $%.2f total. The next closest project used $%.2f. Not necessarily a problem, but worth knowing.", sorted[0].name, sorted[0].cost, totals.EstimatedCostUSD, sorted[1].cost),
				})
			}
		}
	}

	// 8. Conversation efficiency
	if len(sessions) >= 10 {
		var shortSessions, longSessions2 []SessionData
		for _, s := range sessions {
			if s.QueryCount >= 3 && s.QueryCount <= 15 {
				shortSessions = append(shortSessions, s)
			}
			if s.QueryCount > 80 {
				longSessions2 = append(longSessions2, s)
			}
		}
		if len(shortSessions) >= 3 && len(longSessions2) >= 2 {
			shortAvg := 0.0
			for _, s := range shortSessions {
				shortAvg += s.CostUSD / float64(s.QueryCount)
			}
			shortAvg /= float64(len(shortSessions))
			longAvg := 0.0
			for _, s := range longSessions2 {
				longAvg += s.CostUSD / float64(s.QueryCount)
			}
			longAvg /= float64(len(longSessions2))
			if shortAvg > 0 {
				ratio := longAvg / shortAvg
				if ratio >= 2 {
					insights = append(insights, Insight{
						ID:          "conversation-efficiency",
						Type:        "warning",
						Title:       fmt.Sprintf("Each message costs %.1fx more in long conversations ($%.3f vs $%.3f)", ratio, longAvg, shortAvg),
						Description: fmt.Sprintf("In your short conversations (under 15 messages), each message costs ~$%.4f. In your long ones (80+ messages), each message costs ~$%.4f. That's %.1fx more per message, because the AI re-reads the entire history every turn.", shortAvg, longAvg, ratio),
						Action:      "This is the single biggest lever for reducing cost. Start fresh conversations more often.",
					})
				}
			}
		}
	}

	return insights
}

func fmtTokens(n int64) string {
	if n >= 1e9 {
		return fmt.Sprintf("%.1fB", float64(n)/1e9)
	}
	if n >= 1e6 {
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	}
	if n >= 1e3 {
		return fmt.Sprintf("%.1fK", float64(n)/1e3)
	}
	return fmt.Sprintf("%d", n)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func emptyDashboard(fileCount int, parseTime time.Duration) *DashboardData {
	return &DashboardData{
		Projects:       []ProjectData{},
		ModelBreakdown: []ModelBreakdown{},
		DailyUsage:     []DailyUsage{},
		ToolUsage:      []ToolBreakdown{},
		TopPrompts:     []ExpensivePrompt{},
		Insights:       []Insight{},
		ParseTimeMs:    parseTime.Milliseconds(),
		FileCount:      fileCount,
	}
}
