package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"time"

	"newapi-image-task-go/internal/model"
	"newapi-image-task-go/internal/util"
)

type NewAPIClient struct {
	httpClient *http.Client
}

func NewNewAPIClient(timeout time.Duration) *NewAPIClient {
	return &NewAPIClient{httpClient: &http.Client{Timeout: timeout}}
}

func (c *NewAPIClient) GenerateOnce(ctx context.Context, req model.CreateTaskRequest, apiKey string) (model.NormalizedResult, []byte, error) {
	endpoint, err := NormalizeAPIBase(req.APIBase)
	if err != nil {
		return model.NormalizedResult{}, nil, err
	}
	body, err := buildChatPayload(req)
	if err != nil {
		return model.NormalizedResult{}, nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return model.NormalizedResult{}, nil, err
	}
	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Content-Type", "application/json")
	response, err := c.httpClient.Do(request)
	if err != nil {
		return model.NormalizedResult{}, nil, upstreamRequestError(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return model.NormalizedResult{}, nil, err
	}
	if response.StatusCode >= 400 {
		return model.NormalizedResult{}, raw, NewAppErrorDetail(502, "UPSTREAM_ERROR", "NewAPI request failed", string(raw))
	}
	result, err := NormalizeUpstreamResult(raw)
	if err != nil {
		return model.NormalizedResult{}, raw, NewAppErrorDetail(502, "UPSTREAM_NO_IMAGE", "upstream did not return image", err.Error())
	}
	return result, raw, nil
}

func (c *NewAPIClient) FetchModels(ctx context.Context, apiBase string, apiKey string) ([]byte, error) {
	endpoint, err := NormalizeAPIBase(apiBase)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/models", nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+apiKey)
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, upstreamRequestError(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode >= 400 {
		return nil, NewAppErrorDetail(502, "UPSTREAM_ERROR", "NewAPI request failed", string(raw))
	}
	return raw, nil
}

func upstreamRequestError(err error) *AppError {
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &netErr) && netErr.Timeout() {
		return NewAppErrorDetail(504, "TASK_TIMEOUT", "task timeout", err.Error())
	}
	return NewAppErrorDetail(502, "UPSTREAM_NETWORK_ERROR", "upstream request failed", err.Error())
}

func buildChatPayload(req model.CreateTaskRequest) ([]byte, error) {
	payload := map[string]any{
		"model":        req.Model,
		"modalities":   []string{"image", "text"},
		"stream":       false,
		"max_tokens":   req.MaxTokens,
		"image_config": req.ImageConfig,
	}
	if req.Mode == model.ModeTxt2Img {
		payload["messages"] = []any{map[string]any{
			"role":    "user",
			"content": req.Prompt,
		}}
		return json.Marshal(payload)
	}
	content := []any{map[string]any{
		"type": "text",
		"text": req.Prompt,
	}}
	for _, image := range req.Images {
		normalized, _, _, err := util.NormalizeDataURL(image)
		if err != nil {
			return nil, err
		}
		content = append(content, map[string]any{
			"type": "image_url",
			"image_url": map[string]any{
				"url": normalized,
			},
		})
	}
	payload["messages"] = []any{map[string]any{
		"role":    "user",
		"content": content,
	}}
	return json.Marshal(payload)
}
