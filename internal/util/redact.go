package util

import "strings"

func RedactKey(key string) string {
	if key == "" {
		return ""
	}
	if len(key) <= 8 {
		return "***"
	}
	head := key[:3]
	tail := key[len(key)-3:]
	if strings.HasPrefix(key, "sk-") && len(key) > 9 {
		head = key[:5]
		tail = key[len(key)-3:]
	}
	return head + "..." + tail
}
