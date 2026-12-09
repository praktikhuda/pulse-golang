package relay

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// RawToolCallCandidate handles various JSON formats models might produce
type RawToolCallCandidate struct {
	Name       string          `json:"name"`
	Function   string          `json:"function"`
	Arguments  json.RawMessage `json:"arguments"`
	Parameters json.RawMessage `json:"parameters"`
}

// BuildToolSystemPrompt creates a clear, strict system instruction informing
// non-native models that they are running as the reasoning brain for Hermes Agent
// and MUST emit structured <tool_call> XML tags to execute actions.
func BuildToolSystemPrompt(tools []OpenAITool) string {
	if len(tools) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("\n\n# OPERATOR MODE (Hermes Agent Tool Calling Protocol)\n")
	sb.WriteString("You are the autonomous AI reasoning engine for Hermes Agent. You MUST act as an operator.\n")
	sb.WriteString("When you need to inspect files, edit code, run terminal commands, or check system state, do NOT merely suggest or explain them in chat. You MUST invoke the appropriate tool.\n\n")
	sb.WriteString("AVAILABLE TOOLS:\n")

	for _, t := range tools {
		fn := t.Function
		paramStr := "{}"
		if fn.Parameters != nil {
			if b, err := json.Marshal(fn.Parameters); err == nil {
				paramStr = string(b)
			}
		}
		desc := fn.Description
		if desc == "" {
			desc = "No description provided."
		}
		sb.WriteString(fmt.Sprintf("- %s: %s\n  Parameters: %s\n", fn.Name, desc, paramStr))
	}

	sb.WriteString("\nCRITICAL INSTRUCTIONS FOR TOOL EXECUTION:\n")
	sb.WriteString("1. If a user asks you to write code, test, build, or inspect something, ALWAYS call the corresponding tool(s).\n")
	sb.WriteString("2. Every tool invocation MUST be wrapped strictly in XML tags like this:\n")
	sb.WriteString("<tool_call>\n{\"name\": \"<function_name>\", \"arguments\": {<args>}}\n</tool_call>\n")
	sb.WriteString("3. You may call multiple tools sequentially if needed.\n")
	sb.WriteString("4. You may write concise thinking or explanations before or around the <tool_call> tags.\n")
	sb.WriteString("5. When you receive tool execution results, evaluate them and continue until the user's objective is complete.\n")

	return sb.String()
}

var reToolCall = regexp.MustCompile(`(?s)<tool_call>\s*(.*?)\s*</tool_call>`)

// ParseToolCallsFromText extracts all <tool_call>...</tool_call> blocks from text.
// Returns cleaned text (without the tags) and the parsed OpenAIToolCalls.
func ParseToolCallsFromText(content string) (string, []OpenAIToolCall) {
	matches := reToolCall.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content, nil
	}

	var toolCalls []OpenAIToolCall
	var cleanBuilder strings.Builder
	lastIdx := 0

	for i, match := range matches {
		// match[0] to match[1] is full match: <tool_call>...</tool_call>
		// match[2] to match[3] is inner content
		cleanBuilder.WriteString(content[lastIdx:match[0]])
		lastIdx = match[1]

		inner := strings.TrimSpace(content[match[2]:match[3]])
		// Strip markdown code fences if model wrapped it in ```json ... ```
		if strings.HasPrefix(inner, "```") {
			lines := strings.Split(inner, "\n")
			if len(lines) >= 2 {
				inner = strings.Join(lines[1:len(lines)-1], "\n")
				inner = strings.TrimSpace(inner)
			}
		}

		var candidate RawToolCallCandidate
		if err := json.Unmarshal([]byte(inner), &candidate); err == nil {
			name := candidate.Name
			if name == "" {
				name = candidate.Function
			}

			rawArgs := candidate.Arguments
			if len(rawArgs) == 0 {
				rawArgs = candidate.Parameters
			}

			argsStr := "{}"
			if len(rawArgs) > 0 {
				trimmedArgs := strings.TrimSpace(string(rawArgs))
				if strings.HasPrefix(trimmedArgs, "\"") && strings.HasSuffix(trimmedArgs, "\"") {
					// Unquote if it was stringified
					var unquoted string
					if err := json.Unmarshal(rawArgs, &unquoted); err == nil {
						argsStr = unquoted
					} else {
						argsStr = trimmedArgs
					}
				} else {
					argsStr = trimmedArgs
				}
			}

			if name != "" {
				toolCalls = append(toolCalls, OpenAIToolCall{
					ID:   fmt.Sprintf("call_%s_%d", generateRandomHex(8), i),
					Type: "function",
					Function: OpenAIFunctionCall{
						Name:      name,
						Arguments: argsStr,
					},
				})
			}
		}
	}

	cleanBuilder.WriteString(content[lastIdx:])
	cleanText := strings.TrimSpace(cleanBuilder.String())

	return cleanText, toolCalls
}

// ToolStreamFilter handles real-time buffering and parsing of <tool_call> tags
// during SSE text streaming from Codex, Kiro, or other text-based LLMs.
type ToolStreamFilter struct {
	buffer     string
	inTag      bool
	toolCalls  []OpenAIToolCall
	callIndex  int
}

func NewToolStreamFilter() *ToolStreamFilter {
	return &ToolStreamFilter{
		toolCalls: make([]OpenAIToolCall, 0),
	}
}

// Feed processes a new text delta chunk.
// onContent is called when normal chat/thought text is ready to emit.
// onToolCall is called when a completed tool call is parsed from <tool_call>...</tool_call>.
func (f *ToolStreamFilter) Feed(delta string, onContent func(string), onToolCall func(OpenAIToolCall, int)) {
	f.buffer += delta

	for {
		if !f.inTag {
			tagStart := strings.Index(f.buffer, "<tool_call>")
			if tagStart == -1 {
				// Check if buffer ends with a partial prefix of "<tool_call>"
				// Keep potential prefix in buffer, flush the rest
				safeLen := len(f.buffer)
				for i := 1; i < len("<tool_call>"); i++ {
					if strings.HasSuffix(f.buffer, "<tool_call>"[:i]) {
						safeLen = len(f.buffer) - i
						break
					}
				}
				if safeLen > 0 {
					emit := f.buffer[:safeLen]
					f.buffer = f.buffer[safeLen:]
					onContent(emit)
				}
				return
			}

			// We found "<tool_call>"!
			if tagStart > 0 {
				emit := f.buffer[:tagStart]
				onContent(emit)
			}
			f.buffer = f.buffer[tagStart+len("<tool_call>"):]
			f.inTag = true
		}

		if f.inTag {
			tagEnd := strings.Index(f.buffer, "</tool_call>")
			if tagEnd == -1 {
				// Still accumulating the inside of the tool call
				return
			}

			inner := strings.TrimSpace(f.buffer[:tagEnd])
			f.buffer = f.buffer[tagEnd+len("</tool_call>"):]
			f.inTag = false

			// Parse inner JSON
			if strings.HasPrefix(inner, "```") {
				lines := strings.Split(inner, "\n")
				if len(lines) >= 2 {
					inner = strings.Join(lines[1:len(lines)-1], "\n")
					inner = strings.TrimSpace(inner)
				}
			}

			var candidate RawToolCallCandidate
			if err := json.Unmarshal([]byte(inner), &candidate); err == nil {
				name := candidate.Name
				if name == "" {
					name = candidate.Function
				}
				rawArgs := candidate.Arguments
				if len(rawArgs) == 0 {
					rawArgs = candidate.Parameters
				}
				argsStr := "{}"
				if len(rawArgs) > 0 {
					trimmedArgs := strings.TrimSpace(string(rawArgs))
					if strings.HasPrefix(trimmedArgs, "\"") && strings.HasSuffix(trimmedArgs, "\"") {
						var unquoted string
						if err := json.Unmarshal(rawArgs, &unquoted); err == nil {
							argsStr = unquoted
						} else {
							argsStr = trimmedArgs
						}
					} else {
						argsStr = trimmedArgs
					}
				}

				if name != "" {
					tc := OpenAIToolCall{
						ID:   fmt.Sprintf("call_%s_%d", generateRandomHex(8), f.callIndex),
						Type: "function",
						Function: OpenAIFunctionCall{
							Name:      name,
							Arguments: argsStr,
						},
					}
					f.toolCalls = append(f.toolCalls, tc)
					onToolCall(tc, f.callIndex)
					f.callIndex++
				}
			}
		}
	}
}

// Flush emits any remaining buffered text when stream ends.
func (f *ToolStreamFilter) Flush(onContent func(string)) {
	if len(f.buffer) > 0 && !f.inTag {
		onContent(f.buffer)
		f.buffer = ""
	}
}

// HasToolCalls returns true if any tool call was intercepted
func (f *ToolStreamFilter) HasToolCalls() bool {
	return len(f.toolCalls) > 0
}

// ToolCalls returns all captured tool calls
func (f *ToolStreamFilter) ToolCalls() []OpenAIToolCall {
	return f.toolCalls
}
