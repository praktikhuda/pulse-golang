package relay

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

type RelayServer struct {
	cm       *ConfigManager
	tw       *TokenWarmer
	upstream *UpstreamClient
	tm       *TelemetryManager
}

func NewRelayServer(cm *ConfigManager, tw *TokenWarmer, upstream *UpstreamClient) *RelayServer {
	return &RelayServer{
		cm:       cm,
		tw:       tw,
		upstream: upstream,
		tm:       NewTelemetryManager(),
	}
}

func (s *RelayServer) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", s.handleRoot)
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /v1/models", s.handleModels)
	mux.HandleFunc("POST /v1/chat/completions", s.handleChatCompletions)
	mux.HandleFunc("POST /chat/completions", s.handleChatCompletions) // fallback alias

	// Scoped endpoints (e.g. /ag/v1/models, /cx/v1/chat/completions, /groq/v1, /kr/v1, etc.)
	mux.HandleFunc("GET /{scope}/v1/models", s.handleModels)
	mux.HandleFunc("POST /{scope}/v1/chat/completions", s.handleChatCompletions)
	mux.HandleFunc("POST /{scope}/chat/completions", s.handleChatCompletions)

	// Web Dashboard Telemetry API
	mux.HandleFunc("GET /api/stats/overview", s.handleApiStatsOverview)
	mux.HandleFunc("OPTIONS /api/stats/overview", s.handleApiStatsOverview)
	mux.HandleFunc("GET /api/stats/usage", s.handleApiStatsUsage)
	mux.HandleFunc("OPTIONS /api/stats/usage", s.handleApiStatsUsage)
	mux.HandleFunc("GET /api/stats/recent", s.handleApiStatsRecent)
	mux.HandleFunc("OPTIONS /api/stats/recent", s.handleApiStatsRecent)
	mux.HandleFunc("GET /api/quota", s.handleApiQuota)
	mux.HandleFunc("OPTIONS /api/quota", s.handleApiQuota)
	mux.HandleFunc("POST /api/accounts/toggle", s.handleApiAccountToggle)
	mux.HandleFunc("OPTIONS /api/accounts/toggle", s.handleApiAccountToggle)
	mux.HandleFunc("POST /api/accounts/delete", s.handleApiAccountDelete)
	mux.HandleFunc("OPTIONS /api/accounts/delete", s.handleApiAccountDelete)
	mux.HandleFunc("POST /api/accounts/add", s.handleApiAccountAdd)
	mux.HandleFunc("OPTIONS /api/accounts/add", s.handleApiAccountAdd)
	mux.HandleFunc("GET /api/public/summary", s.handlePublicSummary)
	mux.HandleFunc("OPTIONS /api/public/summary", s.handlePublicSummary)
	mux.HandleFunc("POST /api/admin/login", s.handleAdminLogin)
	mux.HandleFunc("OPTIONS /api/admin/login", s.handleAdminLogin)
	mux.HandleFunc("POST /api/admin/logout", s.handleAdminLogout)
	mux.HandleFunc("OPTIONS /api/admin/logout", s.handleAdminLogout)
	mux.HandleFunc("GET /api/admin/me", s.handleAdminMe)

	// Codex OAuth PKCE flow
	mux.HandleFunc("GET /auth/codex/start", s.handleCodexOAuthStart)
	mux.HandleFunc("POST /auth/codex/callback", s.handleCodexOAuthCallback)
	mux.HandleFunc("GET /callback", s.handleCodexOAuthCallback)

	// Kiro OAuth Device Flow
	mux.HandleFunc("GET /auth/kiro/start", s.handleKiroOAuthStart)
	mux.HandleFunc("POST /auth/kiro/poll", s.handleKiroOAuthPoll)
}

func (s *RelayServer) handleRoot(w http.ResponseWriter, r *http.Request) {
	if strings.Contains(r.Header.Get("Accept"), "text/html") {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		html := `<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Unified AI Relay Gateway</title>
<style>
body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #0f172a; color: #f8fafc; margin: 0; padding: 2rem; display: flex; justify-content: center; }
.card { background: #1e293b; border-radius: 12px; padding: 2rem; max-width: 650px; width: 100%; border: 1px solid #334155; box-shadow: 0 10px 25px rgba(0,0,0,0.5); }
h1 { margin-top: 0; color: #38bdf8; font-size: 1.5rem; display: flex; align-items: center; gap: 0.5rem; }
.badge { background: #10b981; color: #022c22; font-size: 0.75rem; font-weight: bold; padding: 0.2rem 0.6rem; border-radius: 9999px; }
p { color: #94a3b8; line-height: 1.6; }
pre { background: #0f172a; padding: 1rem; border-radius: 8px; overflow-x: auto; color: #e2e8f0; border: 1px solid #334155; font-size: 0.85rem; }
.grid { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; margin: 1.5rem 0; }
.box { background: #0f172a; padding: 1rem; border-radius: 8px; border: 1px solid #1e293b; }
.box strong { color: #38bdf8; display: block; margin-bottom: 0.25rem; }
.box span { color: #94a3b8; font-size: 0.8rem; }
a { color: #38bdf8; text-decoration: none; }
a:hover { text-decoration: underline; }
</style>
</head>
<body>
<div class="card">
<h1>Unified AI Relay Gateway <span class="badge">ONLINE</span></h1>
<p>Endpoint OpenAI-Compatible Gateway multi-engine aktif dan siap melayani inferensi teks.</p>
<div class="grid">
<div class="box"><strong>Groq</strong><span>qwen/qwen3.8-27b (~180ms)</span></div>
<div class="box"><strong>Antigravity</strong><span>gemini-3.8-flash-high</span></div>
<div class="box"><strong>Codex</strong><span>gpt-reserve</span></div>
<div class="box"><strong>Kiro</strong><span>claude-haiku-4.5</span></div>
<div class="box"><strong>AISubs</strong><span>deepseek-v4.1-flash</span></div>
<div class="box"><strong>Rinsdev</strong><span>kimi-k3</span></div>
</div>
<h3>Konfigurasi Client / Hermes Desktop</h3>
<pre>Base URL: https://ai.praktik.web.id/v1
API Key : (bebas / apa saja)
Model   : groq/qwen/qwen3.8-27b</pre>
<p>API Reference: <a href="/v1/models">/v1/models</a> &bull; <a href="/health">/health</a></p>
</div>
</body>
</html>`
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(html))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"service":   "Unified AI Relay Gateway",
		"status":    "ok",
		"base_url":  "https://ai.praktik.web.id/v1",
		"endpoints": map[string]string{
			"health":           "/health",
			"models":           "/v1/models",
			"chat_completions": "/v1/chat/completions",
		},
		"message":   "Gateway is online and operational. Use base_url with an OpenAI client or Hermes.",
	})
}

// configReady melaporkan apakah ConfigManager tersedia (kredensial berhasil dimuat).
// Dipakai handler agar tidak nil-panic saat credentials.json hilang/rusak.
func (s *RelayServer) configReady() bool { return s.cm != nil }

// requireConfig menulis error 503 dan mengembalikan false bila config tidak siap.
func (s *RelayServer) requireConfig(w http.ResponseWriter) bool {
	if s.configReady() {
		return true
	}
	s.writeError(w, http.StatusServiceUnavailable, "config_unavailable",
		"Kredensial akun tidak termuat (credentials.json hilang/rusak). Gateway tidak dapat melayani model.")
	return false
}

func (s *RelayServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	status := map[string]any{
		"status":    "ok",
		"service":   "antigravity-relay-gateway",
		"version":   "1.0.0",
		"timestamp": time.Now().Format(time.RFC3339),
	}
	if s.cm != nil {
		status["default_account"] = s.cm.GetDefaultAccountID()
	} else {
		status["status"] = "degraded"
		status["error"] = "credentials_not_loaded"
	}
	if s.tw != nil {
		status["warmer_status"] = s.tw.GetStatus()
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(status)
}

func (s *RelayServer) handleModels(w http.ResponseWriter, r *http.Request) {
	scope := strings.TrimSpace(r.PathValue("scope"))
	if scope == "" {
		scope = r.URL.Query().Get("scope")
	}
	if scope == "" {
		scope = r.URL.Query().Get("provider")
	}

	if !s.requireConfig(w) {
		return
	}
	accounts := s.cm.GetAllAccounts()
	var data []ModelInfo
	now := time.Now().Unix()

	// Provider Model Presets
	providerModels := map[string][]string{
		"antigravity": {
			"gemini-3.8-flash-high",
			"gemini-3.8-flash-medium",
			"gemini-3.8-flash-low",
			"gemini-3.8-flash",
			"gemini-4-hydrogen",
			"hydrogen",
			"gemini-3-flash",
			"gemini-2.5-pro",
			"claude-sonnet-4-6",
			"claude-opus-4-6-thinking",
		},
		"groq": {
			"qwen/qwen3.8-27b",
			"llama-3.3-70b-versatile",
			"llama-3.1-8b-instant",
			"allam-2-7b",
		},
		"codex": {
			"gpt-reserve",
			"gpt-6-luna",
			"gpt-5.6-luna",
			"gpt-5.6-terra",
			"codex-auto-review",
		},
		"kiro": {
			"claude-haiku-4.5",
			"claude-sonnet-5.5",
			"claude-opus-5.5",
			"deepseek-3.2",
			"kimi-k3",
		},
		"openai": {
			"gpt-4o",
			"gpt-4o-mini",
			"o1-preview",
			"o1-mini",
		},
		"aisubs": {
			"deepseek-v4.1-flash",
			"deepseek-v4-flash",
			"deepseek-v4-pro",
			"glm-5.3",
			"glm-5.2",
			"kimi-k3-1",
			"kimi-k2.7",
			"kimi-k2.6",
			"minimax-m3",
		},
		"rinsdev": {
			"kimi-k3",
		},
	}

	// Filter accounts if scope is specified
	targetAccounts := make(map[string]AccountConfig)
	if scope != "" {
		scopeLower := strings.ToLower(scope)
		for accID, acc := range accounts {
			if !acc.IsActive {
				continue
			}
			accKode := strings.ToLower(acc.GetKode())
			provLower := strings.ToLower(acc.Provider)
			if scopeLower == accKode ||
				scopeLower == provLower ||
				(scopeLower == "agy" && provLower == "antigravity") ||
				((scopeLower == "sub" || scopeLower == "aisubs") && (provLower == "openai" || provLower == "aisubs" || provLower == "openai_compatible")) ||
				((scopeLower == "ris" || scopeLower == "rinsdev" || scopeLower == "risdev") && (provLower == "rinsdev" || provLower == "risdev")) ||
				strings.EqualFold(acc.Email, scope) ||
				strings.EqualFold(accID, scope) {
				targetAccounts[accID] = acc
			}
		}
	} else {
		for accID, acc := range accounts {
			if acc.IsActive {
				targetAccounts[accID] = acc
			}
		}
	}

	// If scoped and exactly 1 account matched: use clean model ID (e.g. "gemini-3.8-flash")
	useCleanID := scope != "" && len(targetAccounts) == 1

	for accID, acc := range targetAccounts {
		kode := acc.GetKode()
		email := acc.Email
		if email == "" {
			email = accID
		}
		models := providerModels[acc.Provider]
		if len(acc.Models) > 0 {
			models = acc.Models
		}
		for _, m := range models {
			modelID := fmt.Sprintf("%s/%s/%s", kode, email, m)
			if useCleanID {
				modelID = m
			}
			data = append(data, ModelInfo{
				ID:      modelID,
				Object:  "model",
				Created: now,
				OwnedBy: fmt.Sprintf("%s-%s", acc.Provider, email),
			})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ModelListResponse{
		Object: "list",
		Data:   data,
	})
}

func (s *RelayServer) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, "failed_to_read_body", err.Error())
		return
	}
	defer r.Body.Close()

	var chatReq OpenAIChatRequest
	if err := json.Unmarshal(bodyBytes, &chatReq); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid_json_payload", err.Error())
		return
	}

	if chatReq.Model == "" {
		s.writeError(w, http.StatusBadRequest, "missing_model", "Model field is required")
		return
	}

	scope := strings.TrimSpace(r.PathValue("scope"))
	if scope == "" {
		scope = r.URL.Query().Get("scope")
	}
	if scope == "" {
		scope = r.URL.Query().Get("provider")
	}

	if !s.requireConfig(w) {
		return
	}

	// 1. Route Account, Model & Provider Engine
	accountID, upstreamModel, provider := s.cm.RouteModelScoped(scope, chatReq.Model)
	acc, ok := s.cm.GetAccount(accountID)
	if !ok {
		s.writeError(w, http.StatusNotFound, "account_not_found", fmt.Sprintf("Account '%s' not configured", accountID))
		return
	}

	// 2. Fetch Pre-warmed Access Token (0ms)
	accessToken, err := s.tw.GetAccessToken(accountID)
	if err != nil {
		s.writeError(w, http.StatusUnauthorized, "token_refresh_failed", fmt.Sprintf("Authentication failed for '%s': %v", accountID, err))
		return
	}

	// 3. Dispatch by Provider Engine
	switch provider {
	case "groq":
		if chatReq.Stream {
			s.handleGroqStreaming(w, r, accountID, acc, accessToken, &chatReq, upstreamModel, start)
		} else {
			s.handleGroqNonStreaming(w, r, accountID, acc, accessToken, &chatReq, upstreamModel, start)
		}
	case "openai", "openai_compatible", "aisubs", "rinsdev", "risdev":
		baseURL := acc.BaseURL
		if baseURL == "" {
			baseURL = "https://api.openai.com/v1"
		}
		if chatReq.Stream {
			s.handleOpenAIStreaming(w, r, accountID, acc, baseURL, accessToken, &chatReq, upstreamModel, start)
		} else {
			s.handleOpenAINonStreaming(w, r, accountID, acc, baseURL, accessToken, &chatReq, upstreamModel, start)
		}
	case "codex":
		if chatReq.Stream {
			s.handleCodexStreaming(w, r, accountID, acc, accessToken, &chatReq, upstreamModel, start)
		} else {
			s.handleCodexNonStreaming(w, r, accountID, acc, accessToken, &chatReq, upstreamModel, start)
		}
	case "kiro":
		if chatReq.Stream {
			s.handleKiroStreaming(w, r, accountID, acc, accessToken, &chatReq, upstreamModel, start)
		} else {
			s.handleKiroNonStreaming(w, r, accountID, acc, accessToken, &chatReq, upstreamModel, start)
		}
	default: // antigravity
		projectID := acc.ProjectID
		if projectID == "" {
			projectID = DefaultProjectID
		}

		envelope, err := OpenAIToAntigravity(&chatReq, projectID, upstreamModel)
		if err != nil {
			s.writeError(w, http.StatusBadRequest, "translation_error", err.Error())
			return
		}

		if chatReq.Stream {
			s.handleStreaming(w, r, accountID, acc, accessToken, envelope, &chatReq, chatReq.Model, start)
		} else {
			s.handleNonStreaming(w, r, accountID, acc, accessToken, envelope, &chatReq, chatReq.Model, start)
		}
	}
}

// --- Generic OpenAI Compatible Handlers ---

func (s *RelayServer) handleOpenAINonStreaming(w http.ResponseWriter, r *http.Request, accountID string, acc AccountConfig, baseURL string, apiKey string, chatReq *OpenAIChatRequest, upstreamModel string, start time.Time) {
	ctx := r.Context()
	resp, err := s.upstream.GenerateOpenAI(ctx, baseURL, apiKey, chatReq, upstreamModel)
	if err != nil {
		log.Printf("[OPENAI ERROR] Generation failed: %v", err)
		s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), 0, time.Since(start), http.StatusBadGateway)
		s.writeError(w, http.StatusBadGateway, "upstream_error", err.Error())
		return
	}

	elapsed := time.Since(start)
	log.Printf("[OPENAI SUCCESS] %s (model: %s) completed in %v", upstreamModel, resp.Model, elapsed)

	inTokens := estimateTokens(chatReq)
	outTokens := 50
	if resp.Usage != nil {
		if resp.Usage.PromptTokens > 0 {
			inTokens = resp.Usage.PromptTokens
		}
		if resp.Usage.CompletionTokens > 0 {
			outTokens = resp.Usage.CompletionTokens
		}
	}
	s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, inTokens, outTokens, elapsed, http.StatusOK)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *RelayServer) handleOpenAIStreaming(w http.ResponseWriter, r *http.Request, accountID string, acc AccountConfig, baseURL string, apiKey string, chatReq *OpenAIChatRequest, upstreamModel string, start time.Time) {
	ctx := r.Context()
	streamBody, statusCode, err := s.upstream.StreamOpenAI(ctx, baseURL, apiKey, chatReq, upstreamModel)
	if err != nil {
		log.Printf("[OPENAI STREAM ERROR] %v", err)
		s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), 0, time.Since(start), statusCode)
		s.writeError(w, statusCode, "upstream_stream_error", err.Error())
		return
	}
	defer streamBody.Close()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		s.writeError(w, http.StatusInternalServerError, "streaming_unsupported", "Streaming not supported by server")
		return
	}

	buf := make([]byte, 4096)
	outChars := 0
	for {
		n, readErr := streamBody.Read(buf)
		if n > 0 {
			outChars += n
			_, _ = w.Write(buf[:n])
			flusher.Flush()
		}
		if readErr != nil {
			break
		}
	}
	elapsed := time.Since(start)
	log.Printf("[OPENAI STREAM SUCCESS] %s completed in %v", upstreamModel, elapsed)
	s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), outChars/4, elapsed, http.StatusOK)
}

// --- Groq Handlers ---

func (s *RelayServer) handleGroqNonStreaming(w http.ResponseWriter, r *http.Request, accountID string, acc AccountConfig, apiKey string, chatReq *OpenAIChatRequest, upstreamModel string, start time.Time) {
	ctx := r.Context()
	resp, err := s.upstream.GenerateGroq(ctx, apiKey, chatReq, upstreamModel)
	if err != nil {
		log.Printf("[GROQ ERROR] Generation failed: %v", err)
		s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), 0, time.Since(start), http.StatusBadGateway)
		s.writeError(w, http.StatusBadGateway, "upstream_error", err.Error())
		return
	}

	elapsed := time.Since(start)
	log.Printf("[GROQ SUCCESS] %s completed in %v", upstreamModel, elapsed)

	inTokens := estimateTokens(chatReq)
	outTokens := 50
	if resp.Usage != nil {
		if resp.Usage.PromptTokens > 0 {
			inTokens = resp.Usage.PromptTokens
		}
		if resp.Usage.CompletionTokens > 0 {
			outTokens = resp.Usage.CompletionTokens
		}
	}
	s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, inTokens, outTokens, elapsed, http.StatusOK)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *RelayServer) handleGroqStreaming(w http.ResponseWriter, r *http.Request, accountID string, acc AccountConfig, apiKey string, chatReq *OpenAIChatRequest, upstreamModel string, start time.Time) {
	ctx := r.Context()
	streamBody, statusCode, err := s.upstream.StreamGroq(ctx, apiKey, chatReq, upstreamModel)
	if err != nil {
		log.Printf("[GROQ STREAM ERROR] HTTP %d: %v", statusCode, err)
		s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), 0, time.Since(start), statusCode)
		s.writeError(w, statusCode, "upstream_stream_error", err.Error())
		return
	}
	defer streamBody.Close()

	flusher, ok := w.(http.Flusher)
	if !ok {
		s.writeError(w, http.StatusInternalServerError, "streaming_unsupported", "Streaming not supported by server")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	outChars := 0
	scanner := bufio.NewScanner(streamBody)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		outChars += len(line)
		fmt.Fprintf(w, "%s\n", line)
		if strings.TrimSpace(line) == "" {
			flusher.Flush()
		}
	}
	flusher.Flush()

	elapsed := time.Since(start)
	log.Printf("[GROQ STREAM DONE] %s streamed in %v", upstreamModel, elapsed)
	s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), outChars/4, elapsed, http.StatusOK)
}

// --- Codex Handlers ---

func (s *RelayServer) handleCodexNonStreaming(w http.ResponseWriter, r *http.Request, accountID string, acc AccountConfig, accessToken string, chatReq *OpenAIChatRequest, upstreamModel string, start time.Time) {
	ctx := r.Context()
	resp, err := s.upstream.GenerateCodex(ctx, acc, accessToken, chatReq, upstreamModel)
	if err != nil {
		log.Printf("[CODEX ERROR] Generation failed: %v", err)
		s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), 0, time.Since(start), http.StatusBadGateway)
		s.writeError(w, http.StatusBadGateway, "upstream_error", err.Error())
		return
	}

	elapsed := time.Since(start)
	log.Printf("[CODEX SUCCESS] %s completed in %v", upstreamModel, elapsed)

	inTokens := estimateTokens(chatReq)
	outTokens := 50
	if resp.Usage != nil {
		if resp.Usage.PromptTokens > 0 {
			inTokens = resp.Usage.PromptTokens
		}
		if resp.Usage.CompletionTokens > 0 {
			outTokens = resp.Usage.CompletionTokens
		}
	}
	s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, inTokens, outTokens, elapsed, http.StatusOK)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func sendStreamChunk(w http.ResponseWriter, flusher http.Flusher, respID string, created int64, model string, delta map[string]any, finishReason *string) {
	choice := map[string]any{
		"index": 0,
		"delta": delta,
	}
	if finishReason != nil {
		choice["finish_reason"] = *finishReason
	}
	chunkOut := map[string]any{
		"id":      respID,
		"object":  "chat.completion.chunk",
		"created": created,
		"model":   model,
		"choices": []map[string]any{choice},
	}
	outBytes, _ := json.Marshal(chunkOut)
	fmt.Fprintf(w, "data: %s\n\n", string(outBytes))
	flusher.Flush()
}

func (s *RelayServer) handleCodexStreaming(w http.ResponseWriter, r *http.Request, accountID string, acc AccountConfig, accessToken string, chatReq *OpenAIChatRequest, upstreamModel string, start time.Time) {
	ctx := r.Context()
	streamBody, statusCode, err := s.upstream.StreamCodex(ctx, acc, accessToken, chatReq, upstreamModel)
	if err != nil {
		log.Printf("[CODEX STREAM ERROR] HTTP %d: %v", statusCode, err)
		s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), 0, time.Since(start), statusCode)
		s.writeError(w, statusCode, "upstream_stream_error", err.Error())
		return
	}
	defer streamBody.Close()

	flusher, ok := w.(http.Flusher)
	if !ok {
		s.writeError(w, http.StatusInternalServerError, "streaming_unsupported", "Streaming not supported by server")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	respID := fmt.Sprintf("chatcmpl-codex-%s", generateRandomHex(12))
	created := time.Now().Unix()
	outChars := 0

	toolFilter := NewToolStreamFilter()
	hasTools := len(chatReq.Tools) > 0
	hasNativeToolCalls := false

	toolIndexMap := make(map[int]int)
	nextToolIndex := 0
	getToolIndex := func(rawIdx int) int {
		if idx, ok := toolIndexMap[rawIdx]; ok {
			return idx
		}
		idx := nextToolIndex
		toolIndexMap[rawIdx] = idx
		nextToolIndex++
		return idx
	}

	scanner := bufio.NewScanner(streamBody)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "data: ") {
			continue
		}
		raw := trimmed[6:]
		if raw == "[DONE]" {
			break
		}

		var ev struct {
			Type        string `json:"type"`
			Delta       string `json:"delta"`
			OutputIndex int    `json:"output_index"`
			Item        *struct {
				Type      string `json:"type"`
				ID        string `json:"id"`
				CallID    string `json:"call_id"`
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
				Status    string `json:"status"`
			} `json:"item"`
		}
		if err := json.Unmarshal([]byte(raw), &ev); err == nil {
			switch ev.Type {
			case "response.output_item.added":
				if ev.Item != nil && ev.Item.Type == "function_call" {
					hasNativeToolCalls = true
					callID := ev.Item.CallID
					if callID == "" {
						callID = ev.Item.ID
					}
					tcIdx := getToolIndex(ev.OutputIndex)
					sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{
						"role": "assistant",
						"tool_calls": []map[string]any{
							{
								"index": tcIdx,
								"id":    callID,
								"type":  "function",
								"function": map[string]any{
									"name":      ev.Item.Name,
									"arguments": "",
								},
							},
						},
					}, nil)
				}
			case "response.function_call_arguments.delta":
				if ev.Delta != "" {
					hasNativeToolCalls = true
					tcIdx := getToolIndex(ev.OutputIndex)
					sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{
						"role": "assistant",
						"tool_calls": []map[string]any{
							{
								"index": tcIdx,
								"function": map[string]any{
									"arguments": ev.Delta,
								},
							},
						},
					}, nil)
				}
			case "response.output_item.done":
				if ev.Item != nil && ev.Item.Type == "function_call" {
					hasNativeToolCalls = true
				}
			case "response.output_text.delta":
				if ev.Delta != "" {
					outChars += len(ev.Delta)
					if hasTools && !hasNativeToolCalls {
						toolFilter.Feed(ev.Delta, func(content string) {
							if content == "" {
								return
							}
							sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{
								"role":    "assistant",
								"content": content,
							}, nil)
						}, func(tc OpenAIToolCall, tcIdx int) {
							sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{
								"role": "assistant",
								"tool_calls": []map[string]any{
									{
										"index": tcIdx,
										"id":    tc.ID,
										"type":  "function",
										"function": map[string]any{
											"name":      tc.Function.Name,
											"arguments": tc.Function.Arguments,
										},
									},
								},
							}, nil)
						})
					} else {
						sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{
							"role":    "assistant",
							"content": ev.Delta,
						}, nil)
					}
				}
			}
		}
	}
	if sErr := scanner.Err(); sErr != nil {
		log.Printf("[CODEX SCANNER ERROR] %v", sErr)
	}

	if hasTools {
		if !hasNativeToolCalls {
			toolFilter.Flush(func(content string) {
				if content == "" {
					return
				}
				sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{
					"role":    "assistant",
					"content": content,
				}, nil)
			})
		}

		finishReason := "stop"
		if hasNativeToolCalls || toolFilter.HasToolCalls() {
			finishReason = "tool_calls"
		}
		sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{}, &finishReason)
	} else {
		finishReason := "stop"
		sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{}, &finishReason)
	}

	fmt.Fprintf(w, "data: [DONE]\n\n")
	flusher.Flush()

	elapsed := time.Since(start)
	log.Printf("[CODEX STREAM DONE] %s streamed in %v", upstreamModel, elapsed)
	s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), outChars/4, elapsed, http.StatusOK)
}

// --- Kiro Handlers ---

func (s *RelayServer) handleKiroNonStreaming(w http.ResponseWriter, r *http.Request, accountID string, acc AccountConfig, accessToken string, chatReq *OpenAIChatRequest, upstreamModel string, start time.Time) {
	ctx := r.Context()
	resp, err := s.upstream.GenerateKiro(ctx, acc, accessToken, chatReq, upstreamModel)
	if err != nil {
		log.Printf("[KIRO ERROR] Generation failed: %v", err)
		s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), 0, time.Since(start), http.StatusBadGateway)
		s.writeError(w, http.StatusBadGateway, "upstream_error", err.Error())
		return
	}

	elapsed := time.Since(start)
	log.Printf("[KIRO SUCCESS] %s completed in %v", upstreamModel, elapsed)

	inTokens := estimateTokens(chatReq)
	outTokens := 50
	if resp.Usage != nil {
		if resp.Usage.PromptTokens > 0 {
			inTokens = resp.Usage.PromptTokens
		}
		if resp.Usage.CompletionTokens > 0 {
			outTokens = resp.Usage.CompletionTokens
		}
	}
	s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, inTokens, outTokens, elapsed, http.StatusOK)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *RelayServer) handleKiroStreaming(w http.ResponseWriter, r *http.Request, accountID string, acc AccountConfig, accessToken string, chatReq *OpenAIChatRequest, upstreamModel string, start time.Time) {
	ctx := r.Context()
	streamBody, statusCode, err := s.upstream.StreamKiro(ctx, acc, accessToken, chatReq, upstreamModel)
	if err != nil {
		log.Printf("[KIRO STREAM ERROR] HTTP %d: %v", statusCode, err)
		s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), 0, time.Since(start), statusCode)
		s.writeError(w, statusCode, "upstream_stream_error", err.Error())
		return
	}
	defer streamBody.Close()

	flusher, ok := w.(http.Flusher)
	if !ok {
		s.writeError(w, http.StatusInternalServerError, "streaming_unsupported", "Streaming not supported by server")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	respID := fmt.Sprintf("chatcmpl-kiro-%s", generateRandomHex(12))
	created := time.Now().Unix()
	outChars := 0

	toolFilter := NewToolStreamFilter()
	hasTools := len(chatReq.Tools) > 0

	buf := make([]byte, 2048)
	for {
		n, err := streamBody.Read(buf)
		if n > 0 {
			matches := reKiroText.FindAllSubmatch(buf[:n], -1)
			for _, m := range matches {
				if len(m) > 1 {
					var textDelta string
					if jErr := json.Unmarshal([]byte("\""+string(m[1])+"\""), &textDelta); jErr == nil && textDelta != "" {
						outChars += len(textDelta)
						if hasTools {
							toolFilter.Feed(textDelta, func(content string) {
								if content == "" {
									return
								}
								sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{
									"role":    "assistant",
									"content": content,
								}, nil)
							}, func(tc OpenAIToolCall, tcIdx int) {
								sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{
									"role": "assistant",
									"tool_calls": []map[string]any{
										{
											"index": tcIdx,
											"id":    tc.ID,
											"type":  "function",
											"function": map[string]any{
												"name":      tc.Function.Name,
												"arguments": tc.Function.Arguments,
											},
										},
									},
								}, nil)
							})
						} else {
							sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{
								"role":    "assistant",
								"content": textDelta,
							}, nil)
						}
					}
				}
			}
		}
		if err != nil {
			break
		}
		if bytes.Contains(buf[:n], []byte("turn_end")) || bytes.Contains(buf[:n], []byte("turn_completion")) {
			break
		}
	}

	if hasTools {
		toolFilter.Flush(func(content string) {
			if content == "" {
				return
			}
			sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{
				"role":    "assistant",
				"content": content,
			}, nil)
		})

		finishReason := "stop"
		if toolFilter.HasToolCalls() {
			finishReason = "tool_calls"
		}
		sendStreamChunk(w, flusher, respID, created, chatReq.Model, map[string]any{}, &finishReason)
	}

	fmt.Fprintf(w, "data: [DONE]\n\n")
	flusher.Flush()

	elapsed := time.Since(start)
	log.Printf("[KIRO STREAM DONE] %s streamed in %v", upstreamModel, elapsed)
	s.recordLog(r, accountID, acc.Email, acc.Provider, upstreamModel, estimateTokens(chatReq), outChars/4, elapsed, http.StatusOK)
}

func (s *RelayServer) handleNonStreaming(w http.ResponseWriter, r *http.Request, accountID string, acc AccountConfig, accessToken string, envelope *AntigravityEnvelope, chatReq *OpenAIChatRequest, rawModel string, start time.Time) {
	ctx := r.Context()
	respEnv, err := s.upstream.GenerateContent(ctx, accessToken, envelope)
	if err != nil {
		log.Printf("[RELAY ERROR] Upstream generation failed: %v", err)
		s.recordLog(r, accountID, acc.Email, acc.Provider, envelope.Model, estimateTokens(chatReq), 0, time.Since(start), http.StatusBadGateway)
		s.writeError(w, http.StatusBadGateway, "upstream_error", err.Error())
		return
	}

	openAIResp, err := AntigravityToOpenAI(respEnv, rawModel)
	if err != nil {
		s.recordLog(r, accountID, acc.Email, acc.Provider, envelope.Model, estimateTokens(chatReq), 0, time.Since(start), http.StatusInternalServerError)
		s.writeError(w, http.StatusInternalServerError, "response_translation_error", err.Error())
		return
	}

	elapsed := time.Since(start)
	log.Printf("[RELAY SUCCESS] %s (model: %s) completed in %v", rawModel, envelope.Model, elapsed)

	inTokens := estimateTokens(chatReq)
	outTokens := 50
	if openAIResp.Usage != nil {
		if openAIResp.Usage.PromptTokens > 0 {
			inTokens = openAIResp.Usage.PromptTokens
		}
		if openAIResp.Usage.CompletionTokens > 0 {
			outTokens = openAIResp.Usage.CompletionTokens
		}
	}
	s.recordLog(r, accountID, acc.Email, acc.Provider, envelope.Model, inTokens, outTokens, elapsed, http.StatusOK)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(openAIResp)
}

func (s *RelayServer) handleStreaming(w http.ResponseWriter, r *http.Request, accountID string, acc AccountConfig, accessToken string, envelope *AntigravityEnvelope, chatReq *OpenAIChatRequest, rawModel string, start time.Time) {
	ctx := r.Context()
	streamBody, statusCode, err := s.upstream.StreamGenerateContent(ctx, accessToken, envelope)
	if err != nil {
		log.Printf("[RELAY STREAM ERROR] HTTP %d: %v", statusCode, err)
		s.recordLog(r, accountID, acc.Email, acc.Provider, envelope.Model, estimateTokens(chatReq), 0, time.Since(start), statusCode)
		s.writeError(w, statusCode, "upstream_stream_error", err.Error())
		return
	}
	defer streamBody.Close()

	flusher, ok := w.(http.Flusher)
	if !ok {
		s.writeError(w, http.StatusInternalServerError, "streaming_unsupported", "Streaming not supported by server")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	respID := fmt.Sprintf("chatcmpl-%s", generateRandomHex(12))
	created := time.Now().Unix()

	scanner := bufio.NewScanner(streamBody)
	// Upstream chunks can be large if function calls are present
	buf := make([]byte, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || !strings.HasPrefix(trimmed, "data:") {
			continue
		}

		payload := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
		if payload == "[DONE]" {
			break
		}

		var chunkEnv AntigravityResponseEnvelope
		if err := json.Unmarshal([]byte(payload), &chunkEnv); err != nil {
			continue
		}

		if chunkEnv.Response == nil || len(chunkEnv.Response.Candidates) == 0 {
			continue
		}

		cand := chunkEnv.Response.Candidates[0]
		var textDelta string
		var toolCallDeltas []OpenAIToolCall

		for partIdx, part := range cand.Content.Parts {
			if part.Text != "" {
				textDelta += part.Text
			}
			if part.FunctionCall != nil {
				argsBytes, _ := json.Marshal(part.FunctionCall.Args)
				callID := part.FunctionCall.ID
				if callID == "" {
					callID = fmt.Sprintf("call_%s_%d", generateRandomHex(8), partIdx)
				}
				toolCallDeltas = append(toolCallDeltas, OpenAIToolCall{
					ID:   callID,
					Type: "function",
					Function: OpenAIFunctionCall{
						Name:      part.FunctionCall.Name,
						Arguments: string(argsBytes),
					},
				})
			}
		}

		if textDelta != "" || len(toolCallDeltas) > 0 {
			chunkMsg := OpenAIMessage{
				Role: "assistant",
			}
			if textDelta != "" {
				chunkMsg.Content = textDelta
			}
			if len(toolCallDeltas) > 0 {
				chunkMsg.ToolCalls = toolCallDeltas
			}

			chunkOut := map[string]any{
				"id":      respID,
				"object":  "chat.completion.chunk",
				"created": created,
				"model":   rawModel,
				"choices": []map[string]any{
					{
						"index": 0,
						"delta": chunkMsg,
					},
				},
			}
			outBytes, _ := json.Marshal(chunkOut)
			fmt.Fprintf(w, "data: %s\n\n", string(outBytes))
			flusher.Flush()
		}

		if cand.FinishReason != "" {
			finishReason := "stop"
			if len(toolCallDeltas) > 0 {
				finishReason = "tool_calls"
			} else if cand.FinishReason == "MAX_TOKENS" {
				finishReason = "length"
			}
			finalChunk := map[string]any{
				"id":      respID,
				"object":  "chat.completion.chunk",
				"created": created,
				"model":   rawModel,
				"choices": []map[string]any{
					{
						"index":         0,
						"delta":         map[string]any{},
						"finish_reason": finishReason,
					},
				},
			}
			outBytes, _ := json.Marshal(finalChunk)
			fmt.Fprintf(w, "data: %s\n\n", string(outBytes))
			flusher.Flush()
		}
	}

	fmt.Fprintf(w, "data: [DONE]\n\n")
	flusher.Flush()

	elapsed := time.Since(start)
	log.Printf("[RELAY STREAM DONE] %s (model: %s) streamed in %v", rawModel, envelope.Model, elapsed)
	s.recordLog(r, accountID, acc.Email, acc.Provider, envelope.Model, estimateTokens(chatReq), 50, elapsed, http.StatusOK)
}

func (s *RelayServer) recordLog(r *http.Request, accountID, email, provider, model string, tokensIn, tokensOut int, duration time.Duration, statusCode int) {
	if s.tm == nil {
		return
	}
	clientIP := r.Header.Get("X-Forwarded-For")
	if clientIP == "" {
		clientIP = r.RemoteAddr
	}
	if idx := strings.Index(clientIP, ","); idx != -1 {
		clientIP = strings.TrimSpace(clientIP[:idx])
	}
	if idx := strings.LastIndex(clientIP, ":"); idx != -1 && !strings.Contains(clientIP, "]") {
		clientIP = clientIP[:idx]
	}

	s.tm.RecordRequest(RequestLog{
		Timestamp:  time.Now(),
		Model:      model,
		Provider:   provider,
		AccountID:  accountID,
		Email:      email,
		TokensIn:   tokensIn,
		TokensOut:  tokensOut,
		LatencyMs:  duration.Milliseconds(),
		StatusCode: statusCode,
		ClientIP:   clientIP,
	})
}

func estimateTokens(chatReq *OpenAIChatRequest) int {
	if chatReq == nil {
		return 10
	}
	totalChars := 0
	for _, m := range chatReq.Messages {
		totalChars += len(m.GetContentText())
	}
	toks := totalChars / 4
	if toks < 1 {
		toks = 1
	}
	return toks
}

func (s *RelayServer) writeError(w http.ResponseWriter, code int, errType string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"type":    errType,
			"message": message,
			"code":    code,
		},
	})
}

func (s *RelayServer) writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (s *RelayServer) handleApiStatsOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	stats := s.tm.GetOverview()
	s.writeJSON(w, http.StatusOK, stats)
}

func (s *RelayServer) handleApiStatsUsage(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	ts := s.tm.GetTimeSeries()
	s.writeJSON(w, http.StatusOK, map[string]any{
		"points": ts,
	})
}

func (s *RelayServer) handleApiStatsRecent(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	logs := s.tm.GetRecentLogs(50)
	s.writeJSON(w, http.StatusOK, map[string]any{
		"logs": logs,
	})
}

func (s *RelayServer) handleApiQuota(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	quotas := s.tm.GetQuotaStatus(s.cm, s.tw)
	s.writeJSON(w, http.StatusOK, map[string]any{
		"quotas": quotas,
	})
}

func (s *RelayServer) handleApiAccountToggle(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if r.Method != "POST" {
		s.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}

	var req struct {
		AccountID string `json:"account_id"`
		IsActive  bool   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	acc, ok := s.cm.GetAccount(req.AccountID)
	if !ok {
		s.writeError(w, http.StatusNotFound, "account_not_found", "Account not found")
		return
	}

	acc.IsActive = req.IsActive
	s.cm.AddAccount(req.AccountID, acc)
	s.syncHermesConfig()

	s.writeJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"account_id": req.AccountID,
		"is_active":  req.IsActive,
	})
}

func (s *RelayServer) handleApiAccountDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if r.Method != "POST" {
		s.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}

	var req struct {
		AccountID string `json:"account_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AccountID == "" {
		s.writeError(w, http.StatusBadRequest, "invalid_json", "account_id required")
		return
	}

	if !s.cm.DeleteAccount(req.AccountID) {
		s.writeError(w, http.StatusNotFound, "account_not_found", "Account not found")
		return
	}
	s.syncHermesConfig()

	s.writeJSON(w, http.StatusOK, map[string]any{
		"status":     "deleted",
		"account_id": req.AccountID,
	})
}

func (s *RelayServer) handleApiAccountAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if r.Method != "POST" {
		s.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}

	var req struct {
		Provider string   `json:"provider"`
		ApiKey   string   `json:"api_key"`
		BaseURL  string   `json:"base_url"`
		Email    string   `json:"email"`
		Models   []string `json:"models"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	req.Provider = strings.TrimSpace(strings.ToLower(req.Provider))
	req.ApiKey = strings.TrimSpace(req.ApiKey)
	req.BaseURL = strings.TrimSpace(req.BaseURL)
	if req.Provider == "" || req.ApiKey == "" {
		s.writeError(w, http.StatusBadRequest, "invalid_request", "provider and api_key are required")
		return
	}

	kode := "oai"
	switch req.Provider {
	case "aisubs":
		kode = "sub"
		if req.BaseURL == "" {
			req.BaseURL = "https://api.aisubs.id/v1"
		}
	case "rinsdev", "risdev":
		req.Provider = "rinsdev"
		kode = "ris"
		if req.BaseURL == "" {
			req.BaseURL = "https://api.rinsdev.cloud/v1"
		}
	case "openai":
		if req.BaseURL == "" {
			req.BaseURL = "https://api.openai.com/v1"
		}
	}

	existing := s.cm.GetAllAccounts()
	idx := 1
	accountID := fmt.Sprintf("%s_%d", req.Provider, idx)
	for {
		if _, exists := existing[accountID]; !exists {
			break
		}
		idx++
		accountID = fmt.Sprintf("%s_%d", req.Provider, idx)
	}

	label := strings.TrimSpace(req.Email)
	if label == "" {
		label = accountID
	}

	s.cm.AddAccount(accountID, AccountConfig{
		Kode:     kode,
		Provider: req.Provider,
		Email:    label,
		ApiKey:   req.ApiKey,
		BaseURL:  req.BaseURL,
		IsActive: true,
		Models:   req.Models,
	})
	s.syncHermesConfig()

	s.writeJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"account_id": accountID,
	})
}
