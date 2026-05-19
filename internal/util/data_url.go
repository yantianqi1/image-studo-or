package util

import (
	"encoding/base64"
	"fmt"
	"strings"
)

func NormalizeDataURL(value string) (string, string, []byte, error) {
	if value == "" {
		return "", "", nil, fmt.Errorf("empty image value")
	}
	if strings.HasPrefix(value, "data:") {
		mediaType, data, err := splitDataURL(value)
		if err != nil {
			return "", "", nil, err
		}
		return value, mediaType, data, nil
	}
	data, err := base64.StdEncoding.DecodeString(stripWhitespace(value))
	if err != nil {
		return "", "", nil, err
	}
	return "data:image/png;base64," + stripWhitespace(value), "image/png", data, nil
}

func splitDataURL(value string) (string, []byte, error) {
	header, data, ok := strings.Cut(value, ",")
	if !ok {
		return "", nil, fmt.Errorf("invalid data url")
	}
	mediaType := "image/png"
	if idx := strings.Index(header, ":"); idx >= 0 {
		mediaType = strings.TrimSuffix(header[idx+1:], ";base64")
		if mediaType == "" {
			mediaType = "image/png"
		}
	}
	raw, err := base64.StdEncoding.DecodeString(stripWhitespace(data))
	if err != nil {
		return "", nil, err
	}
	return mediaType, raw, nil
}

func stripWhitespace(value string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', '\t', ' ':
			return -1
		default:
			return r
		}
	}, value)
}
