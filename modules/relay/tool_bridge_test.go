package relay

import (
	"testing"
)

func TestBuildToolSystemPrompt(t *testing.T) {
	tools := []OpenAITool{
		{
			Type: "function",
			Function: OpenAIFunctionDesc{
				Name:        "bash",
				Description: "Execute shell command",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"command": map[string]any{"type": "string"},
					},
					"required": []string{"command"},
				},
			},
		},
	}

	prompt := BuildToolSystemPrompt(tools)
	if prompt == "" {
		t.Fatal("Expected non-empty prompt")
	}
	if !containsStr(prompt, "bash: Execute shell command") {
		t.Errorf("Prompt missing tool description: %s", prompt)
	}
	if !containsStr(prompt, "<tool_call>") {
		t.Errorf("Prompt missing <tool_call> instruction: %s", prompt)
	}
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || (len(s) > len(sub) && (len(sub) == 0 || (s != "" && sub != "" && (s == sub || (len(s) > 0 && len(sub) > 0 && stringContains(s, sub)))))))
}

func stringContains(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestParseToolCallsFromText(t *testing.T) {
	raw := `Saya akan memeriksa folder saat ini.
<tool_call>
{
  "name": "bash",
  "arguments": {"command": "ls -la /workspaces"}
}
</tool_call>
Tunggu sebentar ya.`

	clean, toolCalls := ParseToolCallsFromText(raw)
	if len(toolCalls) != 1 {
		t.Fatalf("Expected 1 tool call, got %d", len(toolCalls))
	}
	if toolCalls[0].Function.Name != "bash" {
		t.Errorf("Expected function name 'bash', got '%s'", toolCalls[0].Function.Name)
	}
	if !stringContains(toolCalls[0].Function.Arguments, "ls -la /workspaces") {
		t.Errorf("Expected arguments to contain command, got '%s'", toolCalls[0].Function.Arguments)
	}
	if stringContains(clean, "<tool_call>") || stringContains(clean, "</tool_call>") {
		t.Errorf("Expected clean text without tags, got: %s", clean)
	}
	if !stringContains(clean, "Saya akan memeriksa folder saat ini.") {
		t.Errorf("Expected clean text to retain intro: %s", clean)
	}
}

func TestToolStreamFilter(t *testing.T) {
	filter := NewToolStreamFilter()

	var emittedContent string
	var emittedCalls []OpenAIToolCall

	onContent := func(c string) {
		emittedContent += c
	}
	onToolCall := func(tc OpenAIToolCall, idx int) {
		emittedCalls = append(emittedCalls, tc)
	}

	chunks := []string{
		"Mulai ",
		"eksekusi.\n",
		"<tool",
		"_call>\n",
		"{\"name\": \"file_editor\", ",
		"\"arguments\": {\"path\": \"test.txt\", \"content\": \"hello\"}}\n",
		"</tool_call>\n",
		"Selesai.",
	}

	for _, c := range chunks {
		filter.Feed(c, onContent, onToolCall)
	}
	filter.Flush(onContent)

	if len(emittedCalls) != 1 {
		t.Fatalf("Expected 1 emitted tool call, got %d", len(emittedCalls))
	}
	if emittedCalls[0].Function.Name != "file_editor" {
		t.Errorf("Expected 'file_editor', got '%s'", emittedCalls[0].Function.Name)
	}
	if !filter.HasToolCalls() {
		t.Errorf("Expected HasToolCalls to be true")
	}
	if stringContains(emittedContent, "<tool_call>") {
		t.Errorf("emittedContent should not contain <tool_call>, got: %s", emittedContent)
	}
	if !stringContains(emittedContent, "Mulai eksekusi.") {
		t.Errorf("Expected intro text in emittedContent, got: %s", emittedContent)
	}
	if !stringContains(emittedContent, "Selesai.") {
		t.Errorf("Expected outro text in emittedContent, got: %s", emittedContent)
	}
}

func TestBuildCodexPayloadWithTools(t *testing.T) {
	req := &OpenAIChatRequest{
		Model: "gpt-reserve",
		Messages: []OpenAIMessage{
			{Role: "user", Content: "Buat file index.js"},
		},
		Tools: []OpenAITool{
			{
				Type: "function",
				Function: OpenAIFunctionDesc{
					Name:        "bash",
					Description: "Execute shell",
				},
			},
		},
	}

	payload := buildCodexPayload(req, "gpt-reserve")
	if len(payload.Tools) != 1 {
		t.Fatalf("Expected 1 native Codex tool, got %d", len(payload.Tools))
	}
	if payload.Tools[0].Name != "bash" {
		t.Errorf("Expected tool name 'bash', got '%s'", payload.Tools[0].Name)
	}
	if len(payload.Input) != 1 {
		t.Errorf("Expected 1 user input message, got %d", len(payload.Input))
	}
}

