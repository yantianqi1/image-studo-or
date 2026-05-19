package service

import (
	"encoding/json"
	"testing"
)

func TestNormalizeResultFromChatCompletionsWithImageURL(t *testing.T) {
	t.Parallel()
	payload := []byte(`{
		"choices":[{"message":{"images":[{"type":"image_url","image_url":{"url":"data:image/png;base64,AAA"}}]}}],
		"usage":{"prompt_tokens":11,"completion_tokens":22,"total_tokens":33}
	}`)

	got, err := NormalizeUpstreamResult(payload)
	if err != nil {
		t.Fatalf("NormalizeUpstreamResult error: %v", err)
	}
	if len(got.Images) != 1 {
		t.Fatalf("images len = %d, want 1", len(got.Images))
	}
	if got.Images[0].DataURL != "data:image/png;base64,AAA" {
		t.Fatalf("data url = %q", got.Images[0].DataURL)
	}
	if got.Usage.InputTokens != 11 || got.Usage.OutputTokens != 22 || got.Usage.TotalTokens != 33 {
		t.Fatalf("usage mismatch: %+v", got.Usage)
	}
	if got.UsageMissing {
		t.Fatalf("usage missing should be false")
	}
}

func TestNormalizeResultFromOpenAIImagesStyle(t *testing.T) {
	t.Parallel()
	payload := map[string]any{
		"data":  []any{map[string]any{"b64_json": "BBB", "url": "https://example.com/x.png"}},
		"usage": map[string]any{"input_tokens": 1, "output_tokens": 2, "total_tokens": 3},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got, err := NormalizeUpstreamResult(raw)
	if err != nil {
		t.Fatalf("NormalizeUpstreamResult error: %v", err)
	}
	if len(got.Images) != 1 {
		t.Fatalf("images len = %d, want 1", len(got.Images))
	}
	if got.Images[0].B64 != "BBB" {
		t.Fatalf("b64 = %q", got.Images[0].B64)
	}
	if got.Usage.InputTokens != 1 || got.Usage.OutputTokens != 2 || got.Usage.TotalTokens != 3 {
		t.Fatalf("usage mismatch: %+v", got.Usage)
	}
}
