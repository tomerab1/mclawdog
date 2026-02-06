package storage

import (
	"time"

	"com.tomerab1.mclawdog/internal/models"
)

type SessionStore interface {
	SaveSession(session models.Session) error
	GetSession(id string) (*models.Session, error)
	GetSessions() ([]models.Session, error)
	DeleteSession(id string) error
	SaveSessionWithTTL(session models.Session, ttl time.Duration) error
}

type LogStore interface {
	SaveLog(entry models.LogEntry) error
	GetLogs(sessionID string, search string, limit int) ([]models.LogEntry, error)
	SearchLogs(query string, since time.Time, limit int) ([]models.LogEntry, error)
}

type Store interface {
	SessionStore
	LogStore
	Close() error
}
