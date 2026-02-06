package models

import "time"

type LogLevel string

const (
	LogLevelStdout LogLevel = "stdout"
	LogLevelStderr LogLevel = "stderr"
)

type LogEntry struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Level     LogLevel  `json:"level"`
	Message   string    `json:"message"`
	SessionID string    `json:"sessionId"`
}
