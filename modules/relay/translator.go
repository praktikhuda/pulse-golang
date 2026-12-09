package relay

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func generateRandomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func OpenAIToAntigravity(req *OpenAIChatRequest, projectID string, modelID string) (*AntigravityEnvelope, error) {
	if projectID == "" {
		projectID = DefaultProjectID
	}

	sessionID := fmt.Sprintf("%s%d", generateRandomHex(16), time.Now().UnixMilli())
	reqID := fmt.Sprintf("req-%s", generateRandomHex(8))

	antigravityReq := AntigravityRequest{
		SessionID: sessionID,
	}

	// 1. Process Messages
	var contents []AntigravityContent
	var systemTexts []string
	toolCallNames := make(map[string]string)

	for _, msg := range req.Messages {
		switch msg.Role {
		case "system":
			txt := msg.GetContentText()
			if txt != "" {
				systemTexts = append(systemTexts, txt)
			}
		case "user":
			txt := msg.GetContentText()
			contents = append(contents, AntigravityContent{
				Role: "user",
				Parts: []AntigravityPart{
					{Text: txt},
				},
			})
		case "assistant":
			var parts []AntigravityPart
			txt := msg.GetContentText()
			if txt != "" {
				parts = append(parts, AntigravityPart{Text: txt})
			}
			// Map Tool Calls from assistant
			for _, tc := range msg.ToolCalls {
				if tc.ID != "" && tc.Function.Name != "" {
					toolCallNames[tc.ID] = tc.Function.Name
				}
				var argsMap map[string]any
				if tc.Function.Arguments != "" {
					_ = json.Unmarshal([]byte(tc.Function.Arguments), &argsMap)
				}
				if argsMap == nil {
					argsMap = make(map[string]any)
				}
				parts = append(parts, AntigravityPart{
					ThoughtSignature: "skip_thought_signature_validator",
					FunctionCall: &AntigravityFuncCall{
						ID:   tc.ID,
						Name: tc.Function.Name,
						Args: argsMap,
					},
				})
			}
			if len(parts) > 0 {
				contents = append(contents, AntigravityContent{
					Role:  "model",
					Parts: parts,
				})
			}
		case "tool":
			// Tool output returned to model
			funcName := msg.Name
			if funcName == "" && msg.ToolCallID != "" {
				funcName = toolCallNames[msg.ToolCallID]
			}
			if funcName == "" {
				funcName = "tool_result"
			}
			var respMap map[string]any
			txt := msg.GetContentText()
			if err := json.Unmarshal([]byte(txt), &respMap); err != nil {
				respMap = map[string]any{"content": txt}
			}
			contents = append(contents, AntigravityContent{
				Role: "user",
				Parts: []AntigravityPart{
					{
						FunctionResponse: &AntigravityFuncResp{
							Name:     funcName,
							Response: respMap,
						},
					},
				},
			})
		}
	}

	// Attach System Instruction
	// Note: Google CloudCode internal gateway has a strict buffer limit on SystemInstruction (~4000 chars).
	// For large system prompts (e.g. Hermes SOUL.md, full persona), prepend to the first user content
	// to avoid upstream HTTP 429 RESOURCE_EXHAUSTED errors.
	const maxSystemInstructionLen = 3000
	totalSysLen := 0
	for _, st := range systemTexts {
		totalSysLen += len(st)
	}

	if totalSysLen > maxSystemInstructionLen {
		combinedSys := strings.Join(systemTexts, "\n\n")
		sysPrefix := fmt.Sprintf("[SYSTEM INSTRUCTION]\n%s\n\n", combinedSys)
		if len(contents) > 0 && contents[0].Role == "user" && len(contents[0].Parts) > 0 {
			contents[0].Parts[0].Text = sysPrefix + contents[0].Parts[0].Text
		} else {
			contents = append([]AntigravityContent{
				{
					Role: "user",
					Parts: []AntigravityPart{
						{Text: sysPrefix},
					},
				},
			}, contents...)
		}
	} else if len(systemTexts) > 0 {
		var parts []AntigravityPart
		for _, st := range systemTexts {
			parts = append(parts, AntigravityPart{Text: st})
		}
		antigravityReq.SystemInstruction = &AntigravityContent{
			Role:  "user",
			Parts: parts,
		}
	}

	antigravityReq.Contents = contents

	// 2. Process Tools & Function Calling
	if len(req.Tools) > 0 {
		var declarations []AntigravityFuncDecl
		for _, t := range req.Tools {
			if t.Type == "function" || t.Type == "" {
				declarations = append(declarations, AntigravityFuncDecl{
					Name:        t.Function.Name,
					Description: t.Function.Description,
					Parameters:  t.Function.Parameters,
				})
			}
		}

		if len(declarations) > 0 {
			antigravityReq.Tools = []AntigravityTool{
				{FunctionDeclarations: declarations},
			}
			antigravityReq.ToolConfig = &AntigravityToolCfg{
				FunctionCallingConfig: map[string]string{
					"mode": "VALIDATED",
				},
			}
		}
	}

	// 3. Process Generation Config
	genConfig := &AntigravityGenConfig{
		MaxOutputTokens: 4096,
		Temperature:     0.7,
	}

	if req.Temperature != nil {
		genConfig.Temperature = *req.Temperature
	}
	if req.TopP != nil {
		genConfig.TopP = *req.TopP
	}
	if req.MaxTokens != nil && *req.MaxTokens > 0 {
		genConfig.MaxOutputTokens = *req.MaxTokens
	}
	if req.MaxCompletionTokens != nil && *req.MaxCompletionTokens > 0 {
		genConfig.MaxOutputTokens = *req.MaxCompletionTokens
	}
	if genConfig.MaxOutputTokens > 16384 {
		genConfig.MaxOutputTokens = 16384
	}

	antigravityReq.GenerationConfig = genConfig

	envelope := &AntigravityEnvelope{
		Project:   projectID,
		Model:     modelID,
		UserAgent: AntigravityUserAgent,
		RequestID: reqID,
		Request:   antigravityReq,
	}

	return envelope, nil
}

func AntigravityToOpenAI(resp *AntigravityResponseEnvelope, rawModel string) (*OpenAIChatResponse, error) {
	if resp == nil || resp.Response == nil {
		return nil, fmt.Errorf("empty upstream response envelope")
	}

	inner := resp.Response
	respID := inner.ResponseID
	if respID == "" {
		respID = fmt.Sprintf("chatcmpl-%s", generateRandomHex(12))
	}

	chatResp := &OpenAIChatResponse{
		ID:      respID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   rawModel,
		Choices: make([]OpenAIChoice, 0),
	}

	if inner.UsageMetadata != nil {
		chatResp.Usage = &OpenAIUsage{
			PromptTokens:     inner.UsageMetadata.PromptTokenCount,
			CompletionTokens: inner.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      inner.UsageMetadata.TotalTokenCount,
		}
	}

	for i, cand := range inner.Candidates {
		msg := &OpenAIMessage{
			Role: "assistant",
		}
		var textContent string
		var toolCalls []OpenAIToolCall

		for partIdx, part := range cand.Content.Parts {
			if part.Text != "" {
				textContent += part.Text
			}
			if part.FunctionCall != nil {
				argsBytes, _ := json.Marshal(part.FunctionCall.Args)
				callID := part.FunctionCall.ID
				if callID == "" {
					callID = fmt.Sprintf("call_%s_%d", generateRandomHex(8), partIdx)
				}
				toolCalls = append(toolCalls, OpenAIToolCall{
					ID:   callID,
					Type: "function",
					Function: OpenAIFunctionCall{
						Name:      part.FunctionCall.Name,
						Arguments: string(argsBytes),
					},
				})
			}
		}

		msg.Content = textContent
		if len(toolCalls) > 0 {
			msg.ToolCalls = toolCalls
		}

		finishReason := "stop"
		if len(toolCalls) > 0 {
			finishReason = "tool_calls"
		} else if cand.FinishReason == "MAX_TOKENS" {
			finishReason = "length"
		} else if cand.FinishReason != "" && cand.FinishReason != "STOP" {
			finishReason = cand.FinishReason
		}

		chatResp.Choices = append(chatResp.Choices, OpenAIChoice{
			Index:        i,
			Message:      msg,
			FinishReason: &finishReason,
		})
	}

	if len(chatResp.Choices) == 0 {
		stopReason := "stop"
		chatResp.Choices = append(chatResp.Choices, OpenAIChoice{
			Index: 0,
			Message: &OpenAIMessage{
				Role:    "assistant",
				Content: "",
			},
			FinishReason: &stopReason,
		})
	}

	return chatResp, nil
}
