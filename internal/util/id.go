package util

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func NewTaskID() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "task_" + hex.EncodeToString(buf), nil
}

func NewRequestID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		panic(fmt.Sprintf("request id random source failed: %v", err))
	}
	return "req_" + hex.EncodeToString(buf)
}

func ImageFileName(taskID string, index int, ext string) string {
	return fmt.Sprintf("%s_%d.%s", taskID, index, ext)
}
