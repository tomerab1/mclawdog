package matcher

import "com.tomerab1.mclawdog/internal/models"

type Matcher interface {
	Feed(line string, level models.LogLevel) *models.LogEntry
	Flush() *models.LogEntry
}
