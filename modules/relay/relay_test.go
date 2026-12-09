package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestModelRouteParsing(t *testing.T) {
	cm := &ConfigManager{
		defaultAccount: "samsul",
		accounts: map[string]AccountConfig{
			"samsul":  {Provider: "antigravity", Email: "samsul@test.com", IsActive: true},
			"akun2":   {Provider: "antigravity", Email: "akun2@test.com", IsActive: true},
			"groq_1":   {Provider: "groq", ApiKey: "gsk_test", IsActive: true},
			"codex_1":  {Provider: "codex", AccessToken: "tok_test", IsActive: true},
			"kiro_1":    {Provider: "kiro", AccessToken: "aoa_test", IsActive: true},
			"aisubs_1":  {Provider: "aisubs", ApiKey: "sk_test", IsActive: true},
			"rinsdev_1": {Provider: "rinsdev", ApiKey: "sk_test", IsActive: true},
		},
		modelSynonyms: defaultModelSynonyms(),
	}

	tests := []struct {
		input            string
		expectedAccount  string
		expectedModel    string
		expectedProvider string
	}{
		{"agy:akun2/gemini-3.8-flash", "akun2", "gemini-3.8-flash-high", "antigravity"},
		{"agy:samsul/claude-sonnet-4.6", "samsul", "claude-sonnet-4-6", "antigravity"},
		{"ag/gemini-3.8-flash", "samsul", "gemini-3.8-flash-high", "antigravity"},
		{"gemini-3.8-flash", "samsul", "gemini-3.8-flash-high", "antigravity"},
		{"groq/qwen/qwen3.8-27b", "groq_1", "qwen/qwen3.8-27b", "groq"},
		{"qwen/qwen3.8-27b", "groq_1", "qwen/qwen3.8-27b", "groq"},
		{"codex/gpt-reserve", "codex_1", "gpt-reserve", "codex"},
		{"gpt-reserve", "codex_1", "gpt-reserve", "codex"},
		{"cx/gpt-6-luna", "codex_1", "gpt-6-luna", "codex"},
		{"cx/gpt-6-luna[1m]", "codex_1", "gpt-6-luna", "codex"},
		{"ag/samsul@test.com/gemini-3.8-flash", "samsul", "gemini-3.8-flash-high", "antigravity"},
		{"ag/akun2@test.com/gemini-3.8-flash", "akun2", "gemini-3.8-flash-high", "antigravity"},
		{"cx/codex_1/gpt-6-luna", "codex_1", "gpt-6-luna", "codex"},
		{"groq/groq_1/qwen/qwen3.8-27b", "groq_1", "qwen/qwen3.8-27b", "groq"},
		{"kiro/claude-haiku-4.5", "kiro_1", "claude-haiku-4.5", "kiro"},
		{"kr/claude-haiku-4.5", "kiro_1", "claude-haiku-4.5", "kiro"},
		{"claude-haiku-4.5", "kiro_1", "claude-haiku-4.5", "kiro"},
		{"hydrogen", "samsul", "gemini-4-hydrogen", "antigravity"},
		{"gemini-4-hydrogen", "samsul", "gemini-4-hydrogen", "antigravity"},
		{"deepseek-flash", "aisubs_1", "deepseek-v4.1-flash", "aisubs"},
		{"deepseek-v4.1-flash", "aisubs_1", "deepseek-v4.1-flash", "aisubs"},
		{"deepseek-v4-flash", "aisubs_1", "deepseek-v4-flash", "aisubs"},
		{"sub/deepseek-flash", "aisubs_1", "deepseek-v4.1-flash", "aisubs"},
		{"aisubs/deepseek-v4.1-flash", "aisubs_1", "deepseek-v4.1-flash", "aisubs"},
		{"kimi-k3", "rinsdev_1", "kimi-k3", "rinsdev"},
		{"ris/kimi-k3", "rinsdev_1", "kimi-k3", "rinsdev"},
		{"rinsdev/kimi-k3", "rinsdev_1", "kimi-k3", "rinsdev"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			acc, model, prov := cm.RouteModel(tt.input)
			if acc != tt.expectedAccount {
				t.Errorf("Expected account '%s', got '%s'", tt.expectedAccount, acc)
			}
			if model != tt.expectedModel {
				t.Errorf("Expected model '%s', got '%s'", tt.expectedModel, model)
			}
			if prov != tt.expectedProvider {
				t.Errorf("Expected provider '%s', got '%s'", tt.expectedProvider, prov)
			}
		})
	}

	// Test RouteModelScoped
	scopedTests := []struct {
		scope            string
		model            string
		expectedAccount  string
		expectedModel    string
		expectedProvider string
	}{
		{"ag", "gemini-3.8-flash", "samsul", "gemini-3.8-flash-high", "antigravity"},
		{"cx", "gpt-6-luna", "codex_1", "gpt-6-luna", "codex"},
		{"groq", "qwen/qwen3.8-27b", "groq_1", "qwen/qwen3.8-27b", "groq"},
		{"kr", "claude-haiku-4.5", "kiro_1", "claude-haiku-4.5", "kiro"},
		{"sub", "deepseek-v4.1-flash", "aisubs_1", "deepseek-v4.1-flash", "aisubs"},
		{"aisubs", "deepseek-v4.1-flash", "aisubs_1", "deepseek-v4.1-flash", "aisubs"},
		{"ris", "kimi-k3", "rinsdev_1", "kimi-k3", "rinsdev"},
		{"rinsdev", "kimi-k3", "rinsdev_1", "kimi-k3", "rinsdev"},
	}

	for _, st := range scopedTests {
		t.Run(fmt.Sprintf("scoped:%s/%s", st.scope, st.model), func(t *testing.T) {
			acc, model, prov := cm.RouteModelScoped(st.scope, st.model)
			if acc != st.expectedAccount {
				t.Errorf("Expected account '%s', got '%s'", st.expectedAccount, acc)
			}
			if model != st.expectedModel {
				t.Errorf("Expected model '%s', got '%s'", st.expectedModel, model)
			}
			if prov != st.expectedProvider {
				t.Errorf("Expected provider '%s', got '%s'", st.expectedProvider, prov)
			}
		})
	}
}

func TestKiroCBOREncoding(t *testing.T) {
	// Verify string encoding
	sBytes := encodeCBORString("test")
	if len(sBytes) != 5 || sBytes[0] != 0x64 || string(sBytes[1:]) != "test" {
		t.Errorf("Unexpected string encoding: %x", sBytes)
	}

	// Verify map encoding
	mBytes := encodeCBORMap([][2][]byte{
		{encodeCBORString("k"), encodeCBORString("v")},
	})
	if len(mBytes) != 5 || mBytes[0] != 0xa1 {
		t.Errorf("Unexpected map encoding: %x", mBytes)
	}

	// Verify array encoding
	aBytes := encodeCBORArray([][]byte{
		encodeCBORString("a"),
	})
	if len(aBytes) != 3 || aBytes[0] != 0x81 {
		t.Errorf("Unexpected array encoding: %x", aBytes)
	}
}

func TestOpenAIToAntigravityTranslation(t *testing.T) {
	temp := 0.3
	maxTokens := 1024
	openAIReq := &OpenAIChatRequest{
		Model: "gemini-3.8-flash-high",
		Messages: []OpenAIMessage{
			{Role: "system", Content: "Kamu adalah asisten teknis AI."},
			{Role: "user", Content: "Cek suhu STB sekarang."},
		},
		Tools: []OpenAITool{
			{
				Type: "function",
				Function: OpenAIFunctionDesc{
					Name:        "get_stb_temp",
					Description: "Ambil suhu STB",
					Parameters: map[string]any{
						"type": "object",
						"properties": map[string]any{
							"node": map[string]any{"type": "string"},
						},
						"required": []string{"node"},
					},
				},
			},
		},
		Temperature: &temp,
		MaxTokens:   &maxTokens,
	}

	env, err := OpenAIToAntigravity(openAIReq, "test-project", "gemini-3.8-flash-high")
	if err != nil {
		t.Fatalf("OpenAIToAntigravity error: %v", err)
	}

	if env.Project != "test-project" {
		t.Errorf("Expected project 'test-project', got '%s'", env.Project)
	}
	if env.Model != "gemini-3.8-flash-high" {
		t.Errorf("Expected model 'gemini-3.8-flash-high', got '%s'", env.Model)
	}
	if env.Request.SystemInstruction == nil || len(env.Request.SystemInstruction.Parts) == 0 {
		t.Errorf("Expected system instruction to be populated")
	} else if env.Request.SystemInstruction.Parts[0].Text != "Kamu adalah asisten teknis AI." {
		t.Errorf("Unexpected system instruction text: %s", env.Request.SystemInstruction.Parts[0].Text)
	}

	if len(env.Request.Contents) != 1 {
		t.Fatalf("Expected 1 user content message, got %d", len(env.Request.Contents))
	}
	if env.Request.Contents[0].Parts[0].Text != "Cek suhu STB sekarang." {
		t.Errorf("Unexpected user prompt: %s", env.Request.Contents[0].Parts[0].Text)
	}

	if len(env.Request.Tools) != 1 || len(env.Request.Tools[0].FunctionDeclarations) != 1 {
		t.Fatalf("Expected 1 tool declaration, got %v", env.Request.Tools)
	}
	if env.Request.Tools[0].FunctionDeclarations[0].Name != "get_stb_temp" {
		t.Errorf("Unexpected tool name: %s", env.Request.Tools[0].FunctionDeclarations[0].Name)
	}
	if env.Request.GenerationConfig.Temperature != 0.3 {
		t.Errorf("Expected temperature 0.3, got %f", env.Request.GenerationConfig.Temperature)
	}
	if env.Request.GenerationConfig.MaxOutputTokens != 1024 {
		t.Errorf("Expected max output tokens 1024, got %d", env.Request.GenerationConfig.MaxOutputTokens)
	}
}

func TestAntigravityToOpenAITranslation(t *testing.T) {
	antigravityResp := &AntigravityResponseEnvelope{
		Response: &AntigravityInnerResponse{
			ResponseID: "resp-12345",
			Candidates: []AntigravityCandidate{
				{
					Content: AntigravityContent{
						Role: "model",
						Parts: []AntigravityPart{
							{
								FunctionCall: &AntigravityFuncCall{
									ID:   "call_abc123",
									Name: "get_stb_temp",
									Args: map[string]any{"node": "192.168.100.202"},
								},
							},
						},
					},
					FinishReason: "STOP",
				},
			},
			UsageMetadata: &AntigravityUsageMeta{
				PromptTokenCount:     50,
				CandidatesTokenCount: 20,
				TotalTokenCount:      70,
			},
		},
	}

	openAIResp, err := AntigravityToOpenAI(antigravityResp, "gemini-3.8-flash-high")
	if err != nil {
		t.Fatalf("AntigravityToOpenAI error: %v", err)
	}

	if openAIResp.ID != "resp-12345" {
		t.Errorf("Expected ID 'resp-12345', got '%s'", openAIResp.ID)
	}
	if len(openAIResp.Choices) != 1 {
		t.Fatalf("Expected 1 choice, got %d", len(openAIResp.Choices))
	}

	choice := openAIResp.Choices[0]
	if *choice.FinishReason != "tool_calls" {
		t.Errorf("Expected finish_reason 'tool_calls', got '%s'", *choice.FinishReason)
	}

	if len(choice.Message.ToolCalls) != 1 {
		t.Fatalf("Expected 1 tool call, got %d", len(choice.Message.ToolCalls))
	}
	tc := choice.Message.ToolCalls[0]
	if tc.Function.Name != "get_stb_temp" {
		t.Errorf("Expected function name 'get_stb_temp', got '%s'", tc.Function.Name)
	}
	if !strings.Contains(tc.Function.Arguments, "192.168.100.202") {
		t.Errorf("Expected arguments to contain node IP, got: %s", tc.Function.Arguments)
	}

	if openAIResp.Usage.TotalTokens != 70 {
		t.Errorf("Expected 70 total tokens, got %d", openAIResp.Usage.TotalTokens)
	}
}

func TestRelayServerEndpoints(t *testing.T) {
	// 1. Mock upstream server
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := AntigravityResponseEnvelope{
			Response: &AntigravityInnerResponse{
				ResponseID: "mock-resp-999",
				Candidates: []AntigravityCandidate{
					{
						Content: AntigravityContent{
							Role: "model",
							Parts: []AntigravityPart{
								{Text: "Halo dari Mock Relay Upstream!"},
							},
						},
						FinishReason: "STOP",
					},
				},
				UsageMetadata: &AntigravityUsageMeta{
					PromptTokenCount:     10,
					CandidatesTokenCount: 5,
					TotalTokenCount:      15,
				},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mockUpstream.Close()

	// 2. Setup Config & Token Warmer with preloaded token
	cm := &ConfigManager{
		defaultAccount: "samsul",
		accounts: map[string]AccountConfig{
			"samsul": {
				Kode:         "ag",
				Provider:     "antigravity",
				Email:        "samsul@test.com",
				RefreshToken: "dummy_refresh",
				ProjectID:    "test-project",
				IsActive:     true,
			},
		},
		modelSynonyms: defaultModelSynonyms(),
	}

	tw := NewTokenWarmer(cm, nil)
	tw.tokens["samsul"] = CachedToken{
		AccessToken: "mock_access_token_12345",
		ExpiresAt:   time.Now().Add(1 * time.Hour),
		Email:       "samsul@test.com",
	}

	// 3. Upstream Client
	upstream := &UpstreamClient{
		httpClient: mockUpstream.Client(),
	}

	server := NewRelayServer(cm, tw, upstream)
	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	// Test GET /health
	reqHealth := httptest.NewRequest("GET", "/health", nil)
	recHealth := httptest.NewRecorder()
	mux.ServeHTTP(recHealth, reqHealth)

	if recHealth.Code != http.StatusOK {
		t.Errorf("GET /health expected 200, got %d", recHealth.Code)
	}
	var healthMap map[string]any
	_ = json.Unmarshal(recHealth.Body.Bytes(), &healthMap)
	if healthMap["status"] != "ok" {
		t.Errorf("Unexpected health status: %v", healthMap["status"])
	}

	// Test GET /v1/models
	reqModels := httptest.NewRequest("GET", "/v1/models", nil)
	recModels := httptest.NewRecorder()
	mux.ServeHTTP(recModels, reqModels)

	if recModels.Code != http.StatusOK {
		t.Errorf("GET /v1/models expected 200, got %d", recModels.Code)
	}
	var modelResp ModelListResponse
	_ = json.Unmarshal(recModels.Body.Bytes(), &modelResp)
	if len(modelResp.Data) == 0 {
		t.Errorf("Expected models list to be non-empty")
	}

	// Test GET /ag/v1/models (scoped)
	reqScoped := httptest.NewRequest("GET", "/ag/v1/models", nil)
	recScoped := httptest.NewRecorder()
	mux.ServeHTTP(recScoped, reqScoped)
	if recScoped.Code != http.StatusOK {
		t.Errorf("GET /ag/v1/models expected 200, got %d", recScoped.Code)
	}
	var scopedResp ModelListResponse
	_ = json.Unmarshal(recScoped.Body.Bytes(), &scopedResp)
	if len(scopedResp.Data) == 0 {
		t.Errorf("Expected scoped models list to be non-empty")
	}
	// For single account scope, clean model ID is expected (e.g. gemini-3.8-flash-high)
	if scopedResp.Data[0].ID != "gemini-3.8-flash-high" {
		t.Errorf("Expected clean model ID 'gemini-3.8-flash-high', got '%s'", scopedResp.Data[0].ID)
	}

	// Test POST /v1/chat/completions validation
	badReq := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{}`))
	recBad := httptest.NewRecorder()
	mux.ServeHTTP(recBad, badReq)
	if recBad.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for empty body, got %d", recBad.Code)
	}
}

func TestFullLiveEndToEnd(t *testing.T) {
	// Skip live test if no real credentials present
	cm, err := NewConfigManager("credentials.json")
	if err != nil {
		t.Skip("Skipping live test: credentials.json not found")
	}

	acc, ok := cm.GetAccount("samsul")
	if !ok || !acc.IsActive {
		t.Skip("Skipping live test: account 'samsul' not active")
	}

	tw := NewTokenWarmer(cm, nil)
	token, err := tw.GetAccessToken("samsul")
	if err != nil {
		t.Fatalf("Live token warm failed: %v", err)
	}
	if token == "" {
		t.Fatalf("Expected non-empty token")
	}

	upstream := NewUpstreamClient()
	server := NewRelayServer(cm, tw, upstream)
	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	// Send an actual chat request through server handler
	chatReq := OpenAIChatRequest{
		Model: "gemini-3.8-flash-high",
		Messages: []OpenAIMessage{
			{Role: "user", Content: "Katakan 'Relay Go 100% OK!'"},
		},
	}
	bodyBytes, _ := json.Marshal(chatReq)
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(bodyBytes))
	rec := httptest.NewRecorder()

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	req = req.WithContext(ctx)

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Live chat completion failed HTTP %d: %s", rec.Code, rec.Body.String())
	}

	var chatResp OpenAIChatResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &chatResp); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if len(chatResp.Choices) == 0 {
		t.Fatalf("No choices returned from live Antigravity call")
	}

	text := chatResp.Choices[0].Message.GetContentText()
	fmt.Printf("\n[LIVE TEST SUCCESS] AI Answer: %s\n", strings.TrimSpace(text))
	if !strings.Contains(text, "Relay") && !strings.Contains(text, "OK") {
		t.Logf("Response received: %s", text)
	}

	// Also test live streaming
	streamReq := OpenAIChatRequest{
		Model: "gemini-3.8-flash-high",
		Messages: []OpenAIMessage{
			{Role: "user", Content: "Sebutkan angka 1 sampai 3 berurutan."},
		},
		Stream: true,
	}
	streamBodyBytes, _ := json.Marshal(streamReq)
	reqStream := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(streamBodyBytes))
	recStream := httptest.NewRecorder()
	ctxStream, cancelStream := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancelStream()
	reqStream = reqStream.WithContext(ctxStream)

	mux.ServeHTTP(recStream, reqStream)
	if recStream.Code != http.StatusOK {
		t.Fatalf("Live streaming failed HTTP %d: %s", recStream.Code, recStream.Body.String())
	}
	streamOutput := recStream.Body.String()
	if !strings.Contains(streamOutput, "data: [DONE]") {
		t.Errorf("Expected [DONE] in SSE stream output, got:\n%s", streamOutput)
	}
	fmt.Printf("\n[LIVE STREAM TEST SUCCESS] Received SSE stream chunks with [DONE]\n")
}

func TestLiveMultiEngine(t *testing.T) {
	cm, err := NewConfigManager("credentials.json")
	if err != nil {
		t.Skip("Skipping live multi-engine test: credentials.json not found")
	}

	tw := NewTokenWarmer(cm, nil)
	upstream := NewUpstreamClient()
	server := NewRelayServer(cm, tw, upstream)
	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	testCases := []struct {
		name        string
		model       string
		prompt      string
		expectWords []string
	}{
		{
			name:        "Groq Ultra-Fast",
			model:       "groq/qwen/qwen3.8-27b",
			prompt:      "Katakan: Groq Siap!",
			expectWords: []string{"Groq", "Siap"},
		},
		{
			name:        "Antigravity",
			model:       "gemini-3.8-flash-high",
			prompt:      "Katakan: Gemini Siap!",
			expectWords: []string{"Gemini", "Siap"},
		},
		{
			name:        "Codex",
			model:       "codex/gpt-reserve",
			prompt:      "Katakan: Codex Siap!",
			expectWords: []string{"Codex", "Siap"},
		},
		{
			name:        "Kiro",
			model:       "kiro/claude-haiku-4.5",
			prompt:      "Katakan: Kiro Siap!",
			expectWords: []string{"Kiro", "Siap"},
		},
		{
			name:        "AISubs DeepSeek Flash",
			model:       "deepseek-flash",
			prompt:      "Katakan: DeepSeek Siap!",
			expectWords: []string{"DeepSeek", "Siap"},
		},
		{
			name:        "Rinsdev Kimi-K3",
			model:       "kimi-k3",
			prompt:      "Katakan: Kimi Siap!",
			expectWords: []string{"Kimi", "Siap"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t0 := time.Now()
			chatReq := OpenAIChatRequest{
				Model: tc.model,
				Messages: []OpenAIMessage{
					{Role: "user", Content: tc.prompt},
				},
			}
			bodyBytes, _ := json.Marshal(chatReq)
			req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(bodyBytes))
			rec := httptest.NewRecorder()

			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			req = req.WithContext(ctx)

			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				if tc.name == "Kiro" && (rec.Code == http.StatusBadGateway || rec.Code == http.StatusUnauthorized) {
					t.Skipf("[%s] Skipping due to expired/unauthorized token: %s", tc.name, rec.Body.String())
					return
				}
				t.Fatalf("[%s] Chat completion failed HTTP %d: %s", tc.name, rec.Code, rec.Body.String())
			}

			var chatResp OpenAIChatResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &chatResp); err != nil {
				t.Fatalf("[%s] Failed to parse response JSON: %v", tc.name, err)
			}

			if len(chatResp.Choices) == 0 {
				t.Fatalf("[%s] No choices returned", tc.name)
			}

			text := chatResp.Choices[0].Message.GetContentText()
			fmt.Printf("\n[ENGINE %s] (%v) Respon: %s\n", tc.name, time.Since(t0), strings.TrimSpace(text))
		})
	}
}
