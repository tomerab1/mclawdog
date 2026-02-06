package app

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"com.tomerab1.mclawdog/internal/service"
	"com.tomerab1.mclawdog/internal/storage"
)

type App struct {
	Logger         *slog.Logger
	Store          storage.Store
	SessionService *service.SessionService
	UIDir          string
}

// Error codes
const (
	ErrInternal      = "INTERNAL_ERROR"
	ErrBadRequest    = "BAD_REQUEST"
	ErrValidation    = "VALIDATION_ERROR"
	ErrNotFound      = "NOT_FOUND"
	ErrBodyRead      = "BODY_READ_ERROR"
	ErrBodyParse     = "BODY_PARSE_ERROR"
	ErrSerialization = "SERIALIZATION_ERROR"
)

type ApiResponse struct {
	Status string            `json:"status"`
	Data   any               `json:"data,omitempty"`
	Err    string            `json:"err,omitempty"`
	Msg    string            `json:"msg,omitempty"`
	Fields map[string]string `json:"fields,omitempty"`
}

func (a App) writeJSON(w http.ResponseWriter, status int, resp ApiResponse) {
	bytes, err := json.Marshal(resp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"status":"error","err":"SERIALIZATION_ERROR","msg":"failed to serialize response"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(bytes)
}

func (a App) WriteSuccess(w http.ResponseWriter, status int, data any) {
	a.writeJSON(w, status, ApiResponse{Status: "success", Data: data})
}

func (a App) WriteError(w http.ResponseWriter, status int, code string, msg string) {
	a.writeJSON(w, status, ApiResponse{Status: "error", Err: code, Msg: msg})
}

func (a App) WriteValidationError(w http.ResponseWriter, fields map[string]string) {
	a.writeJSON(w, http.StatusBadRequest, ApiResponse{
		Status: "error",
		Err:    ErrValidation,
		Msg:    "validation failed",
		Fields: fields,
	})
}
