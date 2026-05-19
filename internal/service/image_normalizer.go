package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"newapi-image-task-go/internal/model"
)

func NormalizeUpstreamResult(payload []byte) (model.NormalizedResult, error) {
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return model.NormalizedResult{}, err
	}
	if images := extractChatImages(raw); len(images) > 0 {
		return model.NormalizedResult{
			Images:       images,
			Usage:        extractUsage(raw["usage"]),
			RawUsage:     raw["usage"],
			UsageMissing: !hasUsage(raw["usage"]),
		}, nil
	}
	if images := extractOpenAIImages(raw); len(images) > 0 {
		return model.NormalizedResult{
			Images:       images,
			Usage:        extractUsage(raw["usage"]),
			RawUsage:     raw["usage"],
			UsageMissing: !hasUsage(raw["usage"]),
		}, nil
	}
	return model.NormalizedResult{}, fmt.Errorf("upstream response contains no images")
}

func extractChatImages(raw map[string]any) []model.NormalizedImage {
	choices, ok := raw["choices"].([]any)
	if !ok || len(choices) == 0 {
		return nil
	}
	first, _ := choices[0].(map[string]any)
	message, _ := first["message"].(map[string]any)
	images, _ := message["images"].([]any)
	result := make([]model.NormalizedImage, 0, len(images))
	for _, item := range images {
		image := extractImageFromAny(item)
		if image.MimeType != "" || image.DataURL != "" || image.URL != "" || image.B64 != "" {
			result = append(result, image)
		}
	}
	return result
}

func extractOpenAIImages(raw map[string]any) []model.NormalizedImage {
	items, ok := raw["data"].([]any)
	if !ok {
		return nil
	}
	result := make([]model.NormalizedImage, 0, len(items))
	for _, item := range items {
		image := extractImageFromAny(item)
		if image.MimeType != "" || image.DataURL != "" || image.URL != "" || image.B64 != "" {
			result = append(result, image)
		}
	}
	return result
}

func extractImageFromAny(value any) model.NormalizedImage {
	item, _ := value.(map[string]any)
	image := model.NormalizedImage{MimeType: "image/png"}
	switch {
	case item == nil:
		return image
	case stringValue(item["b64_json"]) != "":
		image.B64 = stringValue(item["b64_json"])
		if stringValue(item["url"]) != "" {
			image.URL = stringValue(item["url"])
		}
		return image
	case nestedMapString(item, "image_url", "url") != "":
		url := nestedMapString(item, "image_url", "url")
		return imageFromURL(url)
	case nestedMapString(item, "imageUrl", "url") != "":
		url := nestedMapString(item, "imageUrl", "url")
		return imageFromURL(url)
	case stringValue(item["url"]) != "":
		return imageFromURL(stringValue(item["url"]))
	}
	return image
}

func imageFromURL(value string) model.NormalizedImage {
	image := model.NormalizedImage{MimeType: "image/png"}
	if strings.HasPrefix(value, "data:") {
		mediaType := "image/png"
		if idx := strings.Index(value, ";base64,"); idx > 5 {
			mediaType = value[5:idx]
		}
		image.DataURL = value
		image.MimeType = mediaType
		return image
	}
	image.URL = value
	return image
}

func extractUsage(value any) model.NormalizedUsage {
	raw, _ := value.(map[string]any)
	if raw == nil {
		return model.NormalizedUsage{}
	}
	return model.NormalizedUsage{
		InputTokens:  intFromAny(raw["input_tokens"], raw["prompt_tokens"]),
		OutputTokens: intFromAny(raw["output_tokens"], raw["completion_tokens"]),
		TotalTokens:  intFromAny(raw["total_tokens"]),
	}
}

func hasUsage(value any) bool {
	raw, _ := value.(map[string]any)
	return raw != nil && len(raw) > 0
}

func nestedMapString(root map[string]any, key string, child string) string {
	nested, _ := root[key].(map[string]any)
	if nested == nil {
		return ""
	}
	return stringValue(nested[child])
}

func stringValue(value any) string {
	s, _ := value.(string)
	return s
}

func intFromAny(values ...any) int {
	for _, value := range values {
		switch v := value.(type) {
		case float64:
			return int(v)
		case int:
			return v
		case int64:
			return int(v)
		case json.Number:
			if n, err := v.Int64(); err == nil {
				return int(n)
			}
		}
	}
	return 0
}
