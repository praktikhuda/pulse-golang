package relay

import (
	"sync"
	"time"
)

type RequestLog struct {
	ID         string    `json:"id"`
	Timestamp  time.Time `json:"timestamp"`
	Model      string    `json:"model"`
	Provider   string    `json:"provider"`
	AccountID  string    `json:"account_id"`
	Email      string    `json:"email"`
	TokensIn   int       `json:"tokens_in"`
	TokensOut  int       `json:"tokens_out"`
	LatencyMs  int64     `json:"latency_ms"`
	StatusCode int       `json:"status_code"`
	ClientIP   string    `json:"client_ip"`
}

type TimeSeriesPoint struct {
	TimeStr     string `json:"time"`
	Requests    int64  `json:"requests"`
	InputTokens int64  `json:"input_tokens"`
	OutputTokens int64 `json:"output_tokens"`
}

type OverviewStats struct {
	TotalRequests     int64            `json:"total_requests"`
	SuccessRequests   int64            `json:"success_requests"`
	ErrorRequests     int64            `json:"error_requests"`
	TotalInputTokens  int64            `json:"total_input_tokens"`
	TotalOutputTokens int64            `json:"total_output_tokens"`
	TotalCachedTokens int64            `json:"total_cached_tokens"`
	AvgLatencyMs      int64            `json:"avg_latency_ms"`
	SuccessRate       float64          `json:"success_rate"`
	EngineStatus      map[string]bool  `json:"engine_status"`
}

type AccountQuotaStatus struct {
	AccountID      string    `json:"account_id"`
	Kode           string    `json:"kode"`
	Provider       string    `json:"provider"`
	Email          string    `json:"email"`
	IsActive       bool      `json:"is_active"`
	WarmerStatus   string    `json:"warmer_status"`
	WarmerExpiresIn int64   `json:"warmer_expires_in"`
	Requests5h     int       `json:"requests_5h"`
	Limit5h        int       `json:"limit_5h"`
	ResetInMinutes int       `json:"reset_in_minutes"`
	HealthStatus   string    `json:"health_status"` // "healthy", "cooling_down", "inactive"
	LastUsed       time.Time `json:"last_used,omitempty"`
}

type TelemetryManager struct {
	mu                sync.RWMutex
	totalRequests     int64
	successRequests   int64
	errorRequests     int64
	totalInputTokens  int64
	totalOutputTokens int64
	totalLatencyMs    int64
	recentLogs        []RequestLog
	maxRecentLogs     int
	accountRequestTimestamps map[string][]time.Time
}

func NewTelemetryManager() *TelemetryManager {
	return &TelemetryManager{
		maxRecentLogs:            100,
		recentLogs:               make([]RequestLog, 0, 100),
		accountRequestTimestamps: make(map[string][]time.Time),
	}
}

func (tm *TelemetryManager) RecordRequest(logItem RequestLog) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tm.totalRequests++
	if logItem.StatusCode >= 200 && logItem.StatusCode < 400 {
		tm.successRequests++
	} else {
		tm.errorRequests++
	}

	tm.totalInputTokens += int64(logItem.TokensIn)
	tm.totalOutputTokens += int64(logItem.TokensOut)
	tm.totalLatencyMs += logItem.LatencyMs

	// Prepend to recent logs (newest first)
	tm.recentLogs = append([]RequestLog{logItem}, tm.recentLogs...)
	if len(tm.recentLogs) > tm.maxRecentLogs {
		tm.recentLogs = tm.recentLogs[:tm.maxRecentLogs]
	}

	// Record timestamp for 5h rolling window
	if logItem.AccountID != "" {
		list := tm.accountRequestTimestamps[logItem.AccountID]
		list = append(list, logItem.Timestamp)
		// Prune older than 5 hours
		cutoff := time.Now().Add(-5 * time.Hour)
		validStart := 0
		for validStart < len(list) && list[validStart].Before(cutoff) {
			validStart++
		}
		if validStart > 0 {
			list = list[validStart:]
		}
		tm.accountRequestTimestamps[logItem.AccountID] = list
	}
}

func (tm *TelemetryManager) GetOverview() OverviewStats {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	avgLatency := int64(0)
	if tm.totalRequests > 0 {
		avgLatency = tm.totalLatencyMs / tm.totalRequests
	}

	successRate := 100.0
	if tm.totalRequests > 0 {
		successRate = float64(tm.successRequests) / float64(tm.totalRequests) * 100.0
	}

	return OverviewStats{
		TotalRequests:     tm.totalRequests,
		SuccessRequests:   tm.successRequests,
		ErrorRequests:     tm.errorRequests,
		TotalInputTokens:  tm.totalInputTokens,
		TotalOutputTokens: tm.totalOutputTokens,
		TotalCachedTokens: tm.totalInputTokens / 4, // estimate
		AvgLatencyMs:      avgLatency,
		SuccessRate:       successRate,
		EngineStatus: map[string]bool{
			"antigravity": true,
			"codex":       true,
			"groq":        true,
			"kiro":        true,
			"aisubs":      true,
			"rinsdev":     true,
		},
	}
}

func (tm *TelemetryManager) GetRecentLogs(limit int) []RequestLog {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	if limit <= 0 || limit > len(tm.recentLogs) {
		limit = len(tm.recentLogs)
	}

	res := make([]RequestLog, limit)
	copy(res, tm.recentLogs[:limit])
	return res
}

func (tm *TelemetryManager) GetTimeSeries() []TimeSeriesPoint {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	// Group last 24 hours into hour buckets
	now := time.Now()
	buckets := make(map[string]*TimeSeriesPoint)
	var keys []string

	for i := 23; i >= 0; i-- {
		t := now.Add(-time.Duration(i) * time.Hour)
		k := t.Format("15:00")
		buckets[k] = &TimeSeriesPoint{TimeStr: k}
		keys = append(keys, k)
	}

	for _, item := range tm.recentLogs {
		if now.Sub(item.Timestamp) < 24*time.Hour {
			k := item.Timestamp.Format("15:00")
			if pt, exists := buckets[k]; exists {
				pt.Requests++
				pt.InputTokens += int64(item.TokensIn)
				pt.OutputTokens += int64(item.TokensOut)
			}
		}
	}

	result := make([]TimeSeriesPoint, 0, len(keys))
	for _, k := range keys {
		result = append(result, *buckets[k])
	}
	return result
}

func (tm *TelemetryManager) GetQuotaStatus(cm *ConfigManager, tw *TokenWarmer) []AccountQuotaStatus {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	accounts := cm.GetAllAccounts()
	result := make([]AccountQuotaStatus, 0, len(accounts))

	// Known default limits per 5h window
	limits := map[string]int{
		"codex":       100,
		"antigravity": 1000,
		"groq":        500,
		"kiro":        200,
		"aisubs":      1000,
		"rinsdev":     1000,
	}

	for id, acc := range accounts {
		status := AccountQuotaStatus{
			AccountID: id,
			Kode:      acc.GetKode(),
			Provider:  acc.Provider,
			Email:     acc.Email,
			IsActive:  acc.IsActive,
			Limit5h:   limits[acc.Provider],
		}

		if status.Limit5h == 0 {
			status.Limit5h = 100
		}

		// Calculate 5h usage from passive logs
		timestamps := tm.accountRequestTimestamps[id]
		cutoff := time.Now().Add(-5 * time.Hour)
		count := 0
		var oldestInWindow time.Time
		for _, ts := range timestamps {
			if ts.After(cutoff) {
				count++
				if oldestInWindow.IsZero() || ts.Before(oldestInWindow) {
					oldestInWindow = ts
				}
			}
		}
		status.Requests5h = count

		if len(timestamps) > 0 {
			status.LastUsed = timestamps[len(timestamps)-1]
		}

		// Calculate reset in minutes
		if count > 0 && !oldestInWindow.IsZero() {
			windowExpiry := oldestInWindow.Add(5 * time.Hour)
			mins := int(time.Until(windowExpiry).Minutes())
			if mins > 0 {
				status.ResetInMinutes = mins
			}
		}

		// Token Warmer Status
		if acc.IsActive {
			token, err := tw.GetAccessToken(id)
			if err != nil || token == "" {
				status.WarmerStatus = "Error"
				status.HealthStatus = "cooling_down"
			} else {
				status.WarmerStatus = "Fresh"
				status.WarmerExpiresIn = 3599
				if status.Requests5h >= status.Limit5h {
					status.HealthStatus = "cooling_down"
				} else {
					status.HealthStatus = "healthy"
				}
			}
		} else {
			status.WarmerStatus = "Inactive"
			status.HealthStatus = "inactive"
		}

		result = append(result, status)
	}

	return result
}
