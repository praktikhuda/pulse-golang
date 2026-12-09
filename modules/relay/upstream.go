package relay

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type UpstreamClient struct {
	httpClient *http.Client
}

func NewUpstreamClient() *UpstreamClient {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	return &UpstreamClient{
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   120 * time.Second, // Long timeout for large completions
		},
	}
}

func (u *UpstreamClient) setAntigravityHeaders(req *http.Request, accessToken string) {
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", AntigravityUserAgent)
	req.Header.Set("X-Goog-Api-Client", ApiClientHeader)
	req.Header.Set("X-Client-Name", ClientNameHeader)
	req.Header.Set("X-Client-Version", ClientVersionHeader)
}

func (u *UpstreamClient) GenerateContent(ctx context.Context, accessToken string, envelope *AntigravityEnvelope) (*AntigravityResponseEnvelope, error) {
	data, err := json.Marshal(envelope)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal envelope: %w", err)
	}

	url := fmt.Sprintf("%s/v1internal:generateContent", GenerateBaseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to build upstream request: %w", err)
	}

	u.setAntigravityHeaders(req, accessToken)

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upstream network error: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read upstream body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream returned HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var res AntigravityResponseEnvelope
	if err := json.Unmarshal(bodyBytes, &res); err != nil {
		return nil, fmt.Errorf("failed to parse upstream response JSON: %w (body: %s)", err, string(bodyBytes))
	}

	return &res, nil
}

func (u *UpstreamClient) StreamGenerateContent(ctx context.Context, accessToken string, envelope *AntigravityEnvelope) (io.ReadCloser, int, error) {
	data, err := json.Marshal(envelope)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to marshal envelope: %w", err)
	}

	url := fmt.Sprintf("%s/v1internal:streamGenerateContent?alt=sse", GenerateBaseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build upstream stream request: %w", err)
	}

	u.setAntigravityHeaders(req, accessToken)
	req.Header.Set("Accept", "text/event-stream")

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("upstream stream network error: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, resp.StatusCode, fmt.Errorf("upstream stream HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return resp.Body, resp.StatusCode, nil
}

const (
	GroqBaseURL  = "https://api.groq.com/openai/v1/chat/completions"
	CodexBaseURL = "https://chatgpt.com/backend-api/codex/responses"
	KiroBaseURL  = "https://app.kiro.dev/service/KiroWebPortalService/operation/StreamSendMessage"
)

// --- Generic OpenAI Compatible & Groq Upstream ---

func (u *UpstreamClient) GenerateOpenAI(ctx context.Context, endpointURL string, apiKey string, req *OpenAIChatRequest, targetModel string) (*OpenAIChatResponse, error) {
	if endpointURL == "" {
		endpointURL = GroqBaseURL
	} else if !strings.HasSuffix(endpointURL, "/chat/completions") {
		endpointURL = strings.TrimSuffix(endpointURL, "/") + "/chat/completions"
	}

	cloneReq := *req
	cloneReq.Model = targetModel
	cloneReq.Stream = false

	data, err := json.Marshal(cloneReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal openai payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpointURL, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to build openai request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := u.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("upstream network error: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read upstream response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var res OpenAIChatResponse
	if err := json.Unmarshal(bodyBytes, &res); err != nil {
		return nil, fmt.Errorf("failed to parse upstream response: %w", err)
	}
	return &res, nil
}

func (u *UpstreamClient) StreamOpenAI(ctx context.Context, endpointURL string, apiKey string, req *OpenAIChatRequest, targetModel string) (io.ReadCloser, int, error) {
	if endpointURL == "" {
		endpointURL = GroqBaseURL
	} else if !strings.HasSuffix(endpointURL, "/chat/completions") {
		endpointURL = strings.TrimSuffix(endpointURL, "/") + "/chat/completions"
	}

	cloneReq := *req
	cloneReq.Model = targetModel
	cloneReq.Stream = true

	data, err := json.Marshal(cloneReq)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to marshal openai stream payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpointURL, bytes.NewReader(data))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build openai stream request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := u.httpClient.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("upstream stream network error: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, resp.StatusCode, fmt.Errorf("upstream stream HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return resp.Body, resp.StatusCode, nil
}

func (u *UpstreamClient) GenerateGroq(ctx context.Context, apiKey string, req *OpenAIChatRequest, targetModel string) (*OpenAIChatResponse, error) {
	return u.GenerateOpenAI(ctx, GroqBaseURL, apiKey, req, targetModel)
}

func (u *UpstreamClient) StreamGroq(ctx context.Context, apiKey string, req *OpenAIChatRequest, targetModel string) (io.ReadCloser, int, error) {
	return u.StreamOpenAI(ctx, GroqBaseURL, apiKey, req, targetModel)
}

// --- Codex Upstream ---

type codexContentPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type codexTool struct {
	Type        string         `json:"type"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type codexInputItem struct {
	Role      string             `json:"role,omitempty"`
	Type      string             `json:"type,omitempty"`
	Content   []codexContentPart `json:"content,omitempty"`
	CallID    string             `json:"call_id,omitempty"`
	Name      string             `json:"name,omitempty"`
	Arguments string             `json:"arguments,omitempty"`
	Output    string             `json:"output,omitempty"`
}

type codexReasoningConfig struct {
	Effort string `json:"effort"`
}

type codexRequestPayload struct {
	Model        string                `json:"model"`
	Store        bool                  `json:"store"`
	Instructions string                `json:"instructions,omitempty"`
	Reasoning    *codexReasoningConfig `json:"reasoning,omitempty"`
	Input        []codexInputItem      `json:"input"`
	Stream       bool                  `json:"stream"`
	Tools        []codexTool           `json:"tools,omitempty"`
}

func buildCodexPayload(req *OpenAIChatRequest, targetModel string) codexRequestPayload {
	if targetModel == "" || !strings.HasPrefix(targetModel, "gpt-") {
		targetModel = "gpt-reserve"
	}

	var codexTools []codexTool
	for _, t := range req.Tools {
		fn := t.Function
		var params map[string]any
		if fn.Parameters != nil {
			if b, err := json.Marshal(fn.Parameters); err == nil {
				_ = json.Unmarshal(b, &params)
			}
		}
		codexTools = append(codexTools, codexTool{
			Type:        "function",
			Name:        fn.Name,
			Description: fn.Description,
			Parameters:  params,
		})
	}

	var instructionsBuilder strings.Builder
	var input []codexInputItem
	for _, m := range req.Messages {
		if m.Role == "system" {
			txt := m.GetContentText()
			if txt != "" {
				if instructionsBuilder.Len() > 0 {
					instructionsBuilder.WriteString("\n\n")
				}
				instructionsBuilder.WriteString(txt)
			}
			continue
		}

		if m.Role == "tool" {
			// Native tool execution result in Codex backend format
			input = append(input, codexInputItem{
				Type:   "function_call_output",
				CallID: m.ToolCallID,
				Output: m.GetContentText(),
			})
			continue
		}

		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			text := m.GetContentText()
			if text != "" {
				input = append(input, codexInputItem{
					Role: "assistant",
					Content: []codexContentPart{
						{Type: "output_text", Text: text},
					},
				})
			}
			for _, tc := range m.ToolCalls {
				input = append(input, codexInputItem{
					Type:      "function_call",
					CallID:    tc.ID,
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				})
			}
			continue
		}

		role := m.Role
		partType := "input_text"
		if role == "assistant" {
			partType = "output_text"
		}

		text := m.GetContentText()
		if text != "" {
			input = append(input, codexInputItem{
				Role: role,
				Content: []codexContentPart{
					{Type: partType, Text: text},
				},
			})
		}
	}

	if len(input) == 0 {
		input = append(input, codexInputItem{
			Role: "user",
			Content: []codexContentPart{
				{Type: "input_text", Text: "Hello"},
			},
		})
	}

	effort := "high"
	if req.ReasoningEffort != "" {
		effort = req.ReasoningEffort
	}

	return codexRequestPayload{
		Model:        targetModel,
		Store:        false,
		Instructions: instructionsBuilder.String(),
		Reasoning:    &codexReasoningConfig{Effort: effort},
		Input:        input,
		Stream:       true,
		Tools:        codexTools,
	}
}

func (u *UpstreamClient) StreamCodex(ctx context.Context, acc AccountConfig, accessToken string, req *OpenAIChatRequest, targetModel string) (io.ReadCloser, int, error) {
	payload := buildCodexPayload(req, targetModel)
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to marshal codex payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", CodexBaseURL, bytes.NewReader(data))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build codex request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+accessToken)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("originator", "codex_cli_rs")
	httpReq.Header.Set("User-Agent", "codex_cli_rs/0.159.0")
	httpReq.Header.Set("Accept", "text/event-stream")
	if acc.ChatGPTAccountID != "" {
		httpReq.Header.Set("chatgpt-account-id", acc.ChatGPTAccountID)
	}

	resp, err := u.httpClient.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("codex network error: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, resp.StatusCode, fmt.Errorf("codex HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return resp.Body, resp.StatusCode, nil
}

func (u *UpstreamClient) GenerateCodex(ctx context.Context, acc AccountConfig, accessToken string, req *OpenAIChatRequest, targetModel string) (*OpenAIChatResponse, error) {
	stream, code, err := u.StreamCodex(ctx, acc, accessToken, req, targetModel)
	if err != nil {
		return nil, fmt.Errorf("codex generate failed (HTTP %d): %w", code, err)
	}
	defer stream.Close()

	var fullText string
	var toolCalls []OpenAIToolCall
	scanner := bufio.NewScanner(stream)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "data: ") {
			raw := line[6:]
			if raw == "[DONE]" {
				break
			}
			var ev struct {
				Type  string `json:"type"`
				Delta string `json:"delta"`
				Item  *struct {
					Type      string `json:"type"`
					ID        string `json:"id"`
					CallID    string `json:"call_id"`
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
					Status    string `json:"status"`
				} `json:"item"`
			}
			if err := json.Unmarshal([]byte(raw), &ev); err == nil {
				if ev.Type == "response.output_text.delta" {
					fullText += ev.Delta
				} else if ev.Type == "response.output_item.done" && ev.Item != nil && ev.Item.Type == "function_call" {
					callID := ev.Item.CallID
					if callID == "" {
						callID = ev.Item.ID
					}
					toolCalls = append(toolCalls, OpenAIToolCall{
						ID:   callID,
						Type: "function",
						Function: OpenAIFunctionCall{
							Name:      ev.Item.Name,
							Arguments: ev.Item.Arguments,
						},
					})
				}
			}
		}
	}

	stopReason := "stop"
	if len(toolCalls) > 0 {
		stopReason = "tool_calls"
	} else if len(req.Tools) > 0 {
		var parsedCalls []OpenAIToolCall
		fullText, parsedCalls = ParseToolCallsFromText(fullText)
		if len(parsedCalls) > 0 {
			toolCalls = parsedCalls
			stopReason = "tool_calls"
		}
	}

	return &OpenAIChatResponse{
		ID:      fmt.Sprintf("chatcmpl-codex-%s", generateRandomHex(8)),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   targetModel,
		Choices: []OpenAIChoice{
			{
				Index: 0,
				Message: &OpenAIMessage{
					Role:      "assistant",
					Content:   fullText,
					ToolCalls: toolCalls,
				},
				FinishReason: &stopReason,
			},
		},
	}, nil
}

// --- Kiro (AWS Builder ID) Upstream & CBOR ---

func encodeCBORString(s string) []byte {
	b := []byte(s)
	l := len(b)
	if l < 24 {
		return append([]byte{byte(0x60 + l)}, b...)
	} else if l <= 255 {
		return append([]byte{0x78, byte(l)}, b...)
	} else if l <= 65535 {
		return append([]byte{0x79, byte((l >> 8) & 0xff), byte(l & 0xff)}, b...)
	}
	return append([]byte{0x7a, byte((l >> 24) & 0xff), byte((l >> 16) & 0xff), byte((l >> 8) & 0xff), byte(l & 0xff)}, b...)
}

func encodeCBORMap(pairs [][2][]byte) []byte {
	n := len(pairs)
	var header []byte
	if n < 24 {
		header = []byte{byte(0xa0 + n)}
	} else {
		header = []byte{0xb8, byte(n)}
	}
	res := header
	for _, p := range pairs {
		res = append(res, p[0]...)
		res = append(res, p[1]...)
	}
	return res
}

func encodeCBORArray(items [][]byte) []byte {
	n := len(items)
	var header []byte
	if n < 24 {
		header = []byte{byte(0x80 + n)}
	} else {
		header = []byte{0x98, byte(n)}
	}
	res := header
	for _, it := range items {
		res = append(res, it...)
	}
	return res
}

func (u *UpstreamClient) StreamKiro(ctx context.Context, acc AccountConfig, accessToken string, req *OpenAIChatRequest, targetModel string) (io.ReadCloser, int, error) {
	spaceID := acc.SpaceID
	if spaceID == "" {
		spaceID = "8ade45e7-ce34-4134-9435-55ef3ef9e498"
	}
	sessionID := acc.SessionID
	if sessionID == "" {
		sessionID = fmt.Sprintf("session-%d", time.Now().UnixNano())
	}
	profileARN := acc.ProfileARN
	if profileARN == "" {
		profileARN = "arn:aws:codewhisperer:us-east-1:638616132270:profile/AAAACCCCXXXX"
	}
	csrf := acc.CSRFToken
	userID := acc.UserID
	visitorID := acc.VisitorID
	if visitorID == "" {
		visitorID = "1791111121466-rhu8ck4nnf"
	}
	if targetModel == "" {
		targetModel = "claude-haiku-4.5"
	}

	var sb strings.Builder
	if len(req.Tools) > 0 {
		sb.WriteString("System: ")
		sb.WriteString(BuildToolSystemPrompt(req.Tools))
	}

	for _, m := range req.Messages {
		txt := m.GetContentText()
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			var tcBuilder strings.Builder
			if txt != "" {
				tcBuilder.WriteString(txt)
				tcBuilder.WriteString("\n")
			}
			for _, tc := range m.ToolCalls {
				tcBuilder.WriteString(fmt.Sprintf("<tool_call>\n{\"name\": \"%s\", \"arguments\": %s}\n</tool_call>\n", tc.Function.Name, tc.Function.Arguments))
			}
			txt = strings.TrimSpace(tcBuilder.String())
		} else if m.Role == "tool" {
			txt = fmt.Sprintf("[Tool Result for %s: %s]", m.ToolCallID, txt)
		}

		if txt != "" {
			if sb.Len() > 0 {
				sb.WriteString("\n")
			}
			switch m.Role {
			case "system":
				sb.WriteString("System: ")
			case "user", "tool":
				sb.WriteString("User: ")
			case "assistant":
				sb.WriteString("Assistant: ")
			}
			sb.WriteString(txt)
		}
	}
	prompt := sb.String()
	if prompt == "" {
		prompt = "Halo"
	}

	textContent := encodeCBORMap([][2][]byte{
		{encodeCBORString("text"), encodeCBORString(prompt)},
	})
	block := encodeCBORMap([][2][]byte{
		{encodeCBORString("text"), textContent},
	})
	contentBlocks := encodeCBORArray([][]byte{block})

	reqMap := [][2][]byte{
		{encodeCBORString("spaceId"), encodeCBORString(spaceID)},
		{encodeCBORString("sessionId"), encodeCBORString(sessionID)},
		{encodeCBORString("profileArn"), encodeCBORString(profileARN)},
		{encodeCBORString("csrfToken"), encodeCBORString(csrf)},
		{encodeCBORString("modelId"), encodeCBORString(targetModel)},
		{encodeCBORString("contentBlocks"), contentBlocks},
	}
	body := encodeCBORMap(reqMap)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", KiroBaseURL, bytes.NewReader(body))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build kiro request: %w", err)
	}

	cookieStr := fmt.Sprintf("kiro-visitor-id=%s; Idp=BuilderId; AccessToken=%s; SessionToken=%s; UserId=%s",
		visitorID, accessToken, acc.RefreshToken, userID)

	httpReq.Header.Set("accept", "application/cbor, application/json")
	httpReq.Header.Set("content-type", "application/cbor")
	httpReq.Header.Set("authorization", "Bearer "+accessToken)
	httpReq.Header.Set("cookie", cookieStr)
	httpReq.Header.Set("origin", "https://app.kiro.dev")
	httpReq.Header.Set("referer", "https://app.kiro.dev/home")
	httpReq.Header.Set("x-csrf-token", csrf)
	httpReq.Header.Set("x-kiro-userid", userID)
	httpReq.Header.Set("x-kiro-visitorid", visitorID)
	httpReq.Header.Set("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36")
	httpReq.Header.Set("smithy-protocol", "rpc-v2-cbor")

	resp, err := u.httpClient.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("kiro network error: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, resp.StatusCode, fmt.Errorf("kiro HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return resp.Body, resp.StatusCode, nil
}

var reKiroText = regexp.MustCompile(`"content"\s*:\s*\{\s*"text"\s*:\s*"((?:[^"\\]|\\.)*)"`)

func (u *UpstreamClient) GenerateKiro(ctx context.Context, acc AccountConfig, accessToken string, req *OpenAIChatRequest, targetModel string) (*OpenAIChatResponse, error) {
	stream, code, err := u.StreamKiro(ctx, acc, accessToken, req, targetModel)
	if err != nil {
		return nil, fmt.Errorf("kiro generate failed (HTTP %d): %w", code, err)
	}
	defer stream.Close()

	var total bytes.Buffer
	buf := make([]byte, 2048)
	for {
		n, rErr := stream.Read(buf)
		if n > 0 {
			total.Write(buf[:n])
		}
		if rErr != nil {
			break
		}
		if bytes.Contains(buf[:n], []byte("turn_end")) || bytes.Contains(buf[:n], []byte("turn_completion")) {
			break
		}
	}

	var fullText string
	rawBytes := total.Bytes()
	matches := reKiroText.FindAllSubmatch(rawBytes, -1)
	for _, m := range matches {
		if len(m) > 1 {
			var unescaped string
			if err := json.Unmarshal([]byte("\""+string(m[1])+"\""), &unescaped); err == nil {
				fullText += unescaped
			} else {
				fullText += string(m[1])
			}
		}
	}

	stopReason := "stop"
	var toolCalls []OpenAIToolCall
	if len(req.Tools) > 0 {
		var parsedCalls []OpenAIToolCall
		fullText, parsedCalls = ParseToolCallsFromText(fullText)
		if len(parsedCalls) > 0 {
			toolCalls = parsedCalls
			stopReason = "tool_calls"
		}
	}

	return &OpenAIChatResponse{
		ID:      fmt.Sprintf("chatcmpl-kiro-%s", generateRandomHex(8)),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   targetModel,
		Choices: []OpenAIChoice{
			{
				Index: 0,
				Message: &OpenAIMessage{
					Role:      "assistant",
					Content:   strings.TrimSpace(fullText),
					ToolCalls: toolCalls,
				},
				FinishReason: &stopReason,
			},
		},
	}, nil
}
