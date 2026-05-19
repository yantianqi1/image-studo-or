package service

import "fmt"

type AppError struct {
	Message string
	Code    string
	Status  int
	Detail  string
}

func (e *AppError) Error() string {
	if e.Detail == "" {
		return e.Message
	}
	return fmt.Sprintf("%s: %s", e.Message, e.Detail)
}

func NewAppError(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

func NewAppErrorDetail(status int, code, message, detail string) *AppError {
	return &AppError{Status: status, Code: code, Message: message, Detail: detail}
}
