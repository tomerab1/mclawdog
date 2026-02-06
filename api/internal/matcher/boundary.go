package matcher

import (
	"regexp"
	"strings"
	"time"

	"com.tomerab1.mclawdog/internal/models"
	"github.com/google/uuid"
)

type BoundaryMatcher struct {
	sessionID string
	pattern   *regexp.Regexp
	lines     []string
	level     models.LogLevel
}

func NewBoundaryMatcher(sessionID string, pattern *regexp.Regexp) *BoundaryMatcher {
	return &BoundaryMatcher{
		sessionID: sessionID,
		pattern:   pattern,
	}
}

func (m *BoundaryMatcher) Feed(line string, level models.LogLevel) *models.LogEntry {
	if m.pattern.MatchString(line) {
		entry := m.flush()
		m.lines = []string{line}
		m.level = level
		return entry
	}

	m.lines = append(m.lines, line)
	if len(m.lines) == 1 {
		m.level = level
	}
	return nil
}

func (m *BoundaryMatcher) Flush() *models.LogEntry {
	return m.flush()
}

func (m *BoundaryMatcher) flush() *models.LogEntry {
	if len(m.lines) == 0 {
		return nil
	}

	entry := &models.LogEntry{
		ID:        uuid.NewString(),
		Timestamp: time.Now(),
		Level:     m.level,
		Message:   strings.Join(m.lines, "\n"),
		SessionID: m.sessionID,
	}

	m.lines = nil
	return entry
}
