package core

import (
	"encoding/json"
	"testing"
)

func TestNormalizeOpenAIFinishReasonAllowlist(t *testing.T) {
	t.Parallel()
	for _, reason := range []string{"stop", "length", "tool_calls", "content_filter", "function_call"} {
		if got := NormalizeOpenAIFinishReason("test", "m", reason); got != reason {
			t.Fatalf("allowlisted %q became %q", reason, got)
		}
	}
	if got := NormalizeOpenAIFinishReason("test", "m", ""); got != "" {
		t.Fatalf("empty became %q", got)
	}
	if got := NormalizeOpenAIFinishReason("test", "m", "error"); got != "stop" {
		t.Fatalf("error became %q, want stop", got)
	}
	if got := NormalizeOpenAIFinishReason("test", "m", "repeat"); got != "stop" {
		t.Fatalf("repeat became %q, want stop", got)
	}
}

func TestRewriteOpenAIFinishReasonJSON(t *testing.T) {
	t.Parallel()
	in := []byte(`{"id":"c1","model":"deepseek-v4.1-flash","choices":[{"index":0,"delta":{},"finish_reason":"error"}]}`)
	out := RewriteOpenAIFinishReasonJSON("cline", "", in)
	var payload struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(out, &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Choices[0].FinishReason != "stop" {
		t.Fatalf("finish_reason = %q, want stop", payload.Choices[0].FinishReason)
	}

	tool := []byte(`{"choices":[{"finish_reason":"tool_calls"}]}`)
	kept := RewriteOpenAIFinishReasonJSON("cline", "m", tool)
	if string(kept) == string(RewriteOpenAIFinishReasonJSON("cline", "m", []byte(`{"choices":[{"finish_reason":"error"}]}`))) {
		t.Fatal("tool_calls rewrite must not collide with error rewrite")
	}
	var toolPayload struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(kept, &toolPayload); err != nil {
		t.Fatalf("decode tool: %v", err)
	}
	if toolPayload.Choices[0].FinishReason != "tool_calls" {
		t.Fatalf("tool_calls became %q", toolPayload.Choices[0].FinishReason)
	}
}
