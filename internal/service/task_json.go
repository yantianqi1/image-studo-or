package service

import (
	"encoding/json"
	"fmt"

	"newapi-image-task-go/internal/model"
)

func requestJSON(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("json marshal failed: %v", err))
	}
	return string(raw)
}

func taskErrorJSON(message, code, detail string) string {
	return requestJSON(model.TaskErrorEnvelope{Error: model.TaskError{
		Message: message,
		Code:    code,
		Detail:  detail,
	}})
}
