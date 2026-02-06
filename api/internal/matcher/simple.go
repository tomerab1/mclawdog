package matcher

import (
	"time"

	"com.tomerab1.mclawdog/internal/models"
	"github.com/google/uuid"
)

type SimpleMatcher struct {
	sessionID string
}

func NewSimpleMatcher(sessionID string) *SimpleMatcher {
	return &SimpleMatcher{sessionID: sessionID}
}

func (m *SimpleMatcher) Feed(line string, level models.LogLevel) *models.LogEntry {
	return &models.LogEntry{
		ID:        uuid.NewString(),
		Timestamp: time.Now(),
		Level:     level,
		Message:   line,
		SessionID: m.sessionID,
	}
}

func (m *SimpleMatcher) Flush() *models.LogEntry {
	return nil
}
