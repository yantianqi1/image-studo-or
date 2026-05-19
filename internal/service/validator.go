package service

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	"newapi-image-task-go/internal/model"
	"newapi-image-task-go/internal/util"
)

var blockedHosts = map[string]struct{}{
	"localhost":       {},
	"127.0.0.1":       {},
	"0.0.0.0":         {},
	"::1":             {},
	"169.254.169.254": {},
}

func NormalizeAPIBase(input string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(input))
	if err != nil {
		return "", err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("apiBase must use http or https")
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("apiBase host is required")
	}
	path := strings.TrimSuffix(parsed.Path, "/")
	switch {
	case path == "", path == "/":
		path = "/v1"
	case strings.HasSuffix(path, "/v1"):
		// keep as-is
	default:
		path += "/v1"
	}
	parsed.Path = path
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimSuffix(parsed.String(), "/"), nil
}

func ValidateAPIBase(input string, allowedHosts []string, allowAny bool) error {
	normalized, err := NormalizeAPIBase(input)
	if err != nil {
		return err
	}
	parsed, err := url.Parse(normalized)
	if err != nil {
		return err
	}
	host := strings.ToLower(parsed.Hostname())
	if isBlockedHost(host) {
		return NewAppError(400, "API_BASE_NOT_ALLOWED", "apiBase host is not allowed")
	}
	if !allowAny && !isAllowedHost(host, allowedHosts) {
		return NewAppError(400, "API_BASE_NOT_ALLOWED", "apiBase host is not allowed")
	}
	if allowAny {
		if err := rejectPrivateResolution(host); err != nil {
			return NewAppError(400, "API_BASE_NOT_ALLOWED", "apiBase host is not allowed")
		}
	}
	return nil
}

func isAllowedHost(host string, allowed []string) bool {
	for _, item := range allowed {
		if strings.EqualFold(strings.TrimSpace(item), host) {
			return true
		}
	}
	return false
}

func isBlockedHost(host string) bool {
	if _, ok := blockedHosts[host]; ok {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return isPrivateIP(ip)
}

func rejectPrivateResolution(host string) error {
	ip := net.ParseIP(host)
	if ip != nil {
		if isPrivateIP(ip) {
			return fmt.Errorf("private ip")
		}
		return nil
	}
	addrs, err := net.LookupIP(host)
	if err != nil {
		return err
	}
	for _, addr := range addrs {
		if isPrivateIP(addr) {
			return fmt.Errorf("private ip")
		}
	}
	return nil
}

func isPrivateIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsLinkLocalMulticast() || ip.IsLinkLocalUnicast() {
		return true
	}
	v4 := ip.To4()
	if v4 == nil {
		return ip.IsPrivate()
	}
	switch {
	case v4[0] == 10:
		return true
	case v4[0] == 172 && v4[1] >= 16 && v4[1] <= 31:
		return true
	case v4[0] == 192 && v4[1] == 168:
		return true
	case v4[0] == 169 && v4[1] == 254:
		return true
	default:
		return false
	}
}

type TaskInputLimits struct {
	MaxInputImages int
	MaxImageBytes  int64
	MaxTokens      int
}

func ValidateCreateTaskRequest(req model.CreateTaskRequest, limits TaskInputLimits) error {
	switch {
	case strings.TrimSpace(req.APIBase) == "":
		return NewAppError(400, "INVALID_REQUEST", "apiBase is required")
	case strings.TrimSpace(req.APIKey) == "":
		return NewAppError(400, "INVALID_REQUEST", "apiKey is required")
	case strings.TrimSpace(req.Model) == "":
		return NewAppError(400, "INVALID_REQUEST", "model is required")
	case strings.TrimSpace(req.Mode) == "":
		return NewAppError(400, "INVALID_REQUEST", "mode is required")
	case strings.TrimSpace(req.Prompt) == "":
		return NewAppError(400, "INVALID_REQUEST", "prompt is required")
	}
	if req.Mode != model.ModeTxt2Img && req.Mode != model.ModeImg2Img && req.Mode != model.ModeEdit {
		return NewAppError(400, "INVALID_REQUEST", "mode must be txt2img, img2img, or edit")
	}
	if req.N < 1 || req.N > 4 {
		return NewAppError(400, "INVALID_REQUEST", "n must be between 1 and 4")
	}
	if req.MaxTokens < 1 || req.MaxTokens > limits.MaxTokens {
		return NewAppError(400, "INVALID_REQUEST", "max_tokens is out of range")
	}
	if req.ImageConfig == nil {
		return NewAppError(400, "INVALID_REQUEST", "image_config is required")
	}
	if len(req.Images) > limits.MaxInputImages {
		return NewAppError(400, "INVALID_REQUEST", "too many images")
	}
	if req.Mode != model.ModeTxt2Img && len(req.Images) == 0 {
		return NewAppError(400, "INVALID_REQUEST", "images are required for this mode")
	}
	if err := validateInputImages(req.Images, limits.MaxImageBytes); err != nil {
		return err
	}
	return nil
}

func validateInputImages(images []string, maxBytes int64) error {
	for _, image := range images {
		_, _, data, err := util.NormalizeDataURL(image)
		if err != nil {
			return NewAppErrorDetail(400, "INVALID_REQUEST", "invalid image input", err.Error())
		}
		if int64(len(data)) > maxBytes {
			return NewAppError(400, "INVALID_REQUEST", "image is too large")
		}
	}
	return nil
}
