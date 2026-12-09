package relay

import "encoding/json"

// OpenAI Chat Completion Data Models

type OpenAIChatRequest struct {
	Model               string          `json:"model"`
	Messages            []OpenAIMessage `json:"messages"`
	Tools               []OpenAITool    `json:"tools,omitempty"`
	ToolChoice          any             `json:"tool_choice,omitempty"`
	Temperature         *float64        `json:"temperature,omitempty"`
	TopP                *float64        `json:"top_p,omitempty"`
	MaxTokens           *int            `json:"max_tokens,omitempty"`
	MaxCompletionTokens *int            `json:"max_completion_tokens,omitempty"`
	Stream              bool            `json:"stream,omitempty"`
	StreamOptions       any             `json:"stream_options,omitempty"`
	ReasoningEffort     string          `json:"reasoning_effort,omitempty"`
}

type OpenAIMessage struct {
	Role       string           `json:"role"`
	Content    any              `json:"content"` // can be string or []interface{}
	Name       string           `json:"name,omitempty"`
	ToolCalls  []OpenAIToolCall `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

func (m *OpenAIMessage) GetContentText() string {
	if m.Content == nil {
		return ""
	}
	switch v := m.Content.(type) {
	case string:
		return v
	case []any:
		var result string
		for _, part := range v {
			if pMap, ok := part.(map[string]any); ok {
				if text, ok := pMap["text"].(string); ok {
					result += text
				}
			}
		}
		return result
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

type OpenAITool struct {
	Type     string             `json:"type"`
	Function OpenAIFunctionDesc `json:"function"`
}

type OpenAIFunctionDesc struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  any    `json:"parameters,omitempty"`
}

type OpenAIToolCall struct {
	ID       string             `json:"id"`
	Type     string             `json:"type"`
	Function OpenAIFunctionCall `json:"function"`
}

type OpenAIFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type OpenAIChatResponse struct {
	ID      string         `json:"id"`
	Object  string         `json:"object"`
	Created int64          `json:"created"`
	Model   string         `json:"model"`
	Choices []OpenAIChoice `json:"choices"`
	Usage   *OpenAIUsage   `json:"usage,omitempty"`
}

type OpenAIChoice struct {
	Index        int            `json:"index"`
	Message      *OpenAIMessage `json:"message,omitempty"`
	Delta        *OpenAIMessage `json:"delta,omitempty"`
	FinishReason *string        `json:"finish_reason,omitempty"`
}

type OpenAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type ModelInfo struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

type ModelListResponse struct {
	Object string      `json:"object"`
	Data   []ModelInfo `json:"data"`
}

// Antigravity CloudCode Data Models

type AntigravityEnvelope struct {
	Project   string             `json:"project"`
	Model     string             `json:"model"`
	UserAgent string             `json:"userAgent"`
	RequestID string             `json:"requestId"`
	Request   AntigravityRequest `json:"request"`
}

type AntigravityRequest struct {
	Contents          []AntigravityContent  `json:"contents"`
	SystemInstruction *AntigravityContent   `json:"systemInstruction,omitempty"`
	Tools             []AntigravityTool     `json:"tools,omitempty"`
	ToolConfig        *AntigravityToolCfg   `json:"toolConfig,omitempty"`
	GenerationConfig  *AntigravityGenConfig `json:"generationConfig,omitempty"`
	SessionID         string                `json:"sessionId"`
}

type AntigravityContent struct {
	Role  string            `json:"role"`
	Parts []AntigravityPart `json:"parts"`
}

type AntigravityPart struct {
	Text             string                        `json:"text,omitempty"`
	ThoughtSignature string                        `json:"thoughtSignature,omitempty"`
	FunctionCall     *AntigravityFuncCall          `json:"functionCall,omitempty"`
	FunctionResponse *AntigravityFuncResp          `json:"functionResponse,omitempty"`
}

type AntigravityFuncCall struct {
	ID   string         `json:"id,omitempty"`
	Name string         `json:"name"`
	Args map[string]any `json:"args,omitempty"`
}

type AntigravityFuncResp struct {
	Name     string         `json:"name"`
	Response map[string]any `json:"response"`
}

type AntigravityTool struct {
	FunctionDeclarations []AntigravityFuncDecl `json:"functionDeclarations"`
}

type AntigravityFuncDecl struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  any    `json:"parameters,omitempty"`
}

type AntigravityToolCfg struct {
	FunctionCallingConfig map[string]string `json:"functionCallingConfig"`
}

type AntigravityGenConfig struct {
	Temperature     float64 `json:"temperature,omitempty"`
	TopP            float64 `json:"topP,omitempty"`
	TopK            int     `json:"topK,omitempty"`
	MaxOutputTokens int     `json:"maxOutputTokens,omitempty"`
}

type AntigravityResponseEnvelope struct {
	Response *AntigravityInnerResponse `json:"response,omitempty"`
	TraceID  string                    `json:"traceId,omitempty"`
}

type AntigravityInnerResponse struct {
	Candidates    []AntigravityCandidate `json:"candidates,omitempty"`
	UsageMetadata *AntigravityUsageMeta  `json:"usageMetadata,omitempty"`
	ModelVersion  string                 `json:"modelVersion,omitempty"`
	ResponseID    string                 `json:"responseId,omitempty"`
}

type AntigravityCandidate struct {
	Content      AntigravityContent `json:"content"`
	FinishReason string             `json:"finishReason,omitempty"`
}

type AntigravityUsageMeta struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
	ThoughtsTokenCount   int `json:"thoughtsTokenCount,omitempty"`
}
