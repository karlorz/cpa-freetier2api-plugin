package core

import (
	"encoding/json"
	"strings"

	"freetier2api-plugin/internal/logger"
)

// IsAllowlistedOpenAIFinishReason reports whether reason is a value grokgod
// and other strict OpenAI clients accept on Chat Completions.
func IsAllowlistedOpenAIFinishReason(reason string) bool {
	switch strings.TrimSpace(reason) {
	case "stop", "length", "tool_calls", "content_filter", "function_call":
		return true
	default:
		return false
	}
}

// NormalizeOpenAIFinishReason maps unknown non-empty finish_reason values to
// "stop". Empty stays empty so stream deltas can keep a null terminator.
func NormalizeOpenAIFinishReason(vendor, model, reason string) string {
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		return ""
	}
	if IsAllowlistedOpenAIFinishReason(trimmed) {
		return trimmed
	}
	logger.Info("normalized unknown finish_reason vendor=%s model=%s original=%s -> stop", vendor, model, trimmed)
	return "stop"
}

// RewriteOpenAIFinishReasonJSON rewrites choices[].finish_reason on an OpenAI
// Chat Completions JSON object. Non-JSON payloads are returned unchanged.
func RewriteOpenAIFinishReasonJSON(vendor, model string, payload []byte) []byte {
	var root map[string]any
	if errUnmarshal := json.Unmarshal(payload, &root); errUnmarshal != nil {
		return payload
	}
	modelName := strings.TrimSpace(model)
	if got, okModel := root["model"].(string); okModel && strings.TrimSpace(got) != "" {
		modelName = strings.TrimSpace(got)
	}
	if !rewriteFinishReasonsInValue(vendor, modelName, root) {
		return payload
	}
	out, errMarshal := json.Marshal(root)
	if errMarshal != nil {
		return payload
	}
	return out
}

func rewriteFinishReasonsInValue(vendor, model string, root map[string]any) bool {
	choices, okChoices := root["choices"].([]any)
	if !okChoices {
		return false
	}
	changed := false
	for _, item := range choices {
		choice, okChoice := item.(map[string]any)
		if !okChoice {
			continue
		}
		reason, okReason := choice["finish_reason"].(string)
		if !okReason || strings.TrimSpace(reason) == "" {
			continue
		}
		next := NormalizeOpenAIFinishReason(vendor, model, reason)
		if next != reason {
			choice["finish_reason"] = next
			changed = true
		}
	}
	return changed
}
