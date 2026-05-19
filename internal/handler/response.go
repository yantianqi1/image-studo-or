package handler

import (
	"encoding/json"
	"net/http"

	"newapi-image-task-go/internal/model"
	"newapi-image-task-go/internal/service"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	if appErr, ok := err.(*service.AppError); ok {
		writeJSON(w, appErr.Status, model.TaskErrorEnvelope{Error: model.TaskError{
			Message: appErr.Message,
			Code:    appErr.Code,
			Detail:  appErr.Detail,
		}})
		return
	}
	writeJSON(w, http.StatusInternalServerError, model.TaskErrorEnvelope{Error: model.TaskError{
		Message: "server error",
		Code:    "SERVER_ERROR",
	}})
}
