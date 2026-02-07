package models

import "time"

type MatcherConfig struct {
	Type    string `json:"type"`              // "simple" or "boundary"
	Pattern string `json:"pattern,omitempty"` // regex pattern for boundary matcher
}

type Session struct {
	ID          string        `json:"id"`
	Command     string        `json:"command"`
	StartedAt   time.Time     `json:"startedAt"`
	EndedAt     *time.Time    `json:"endedAt,omitempty"`
	PID         int           `json:"pid"`
	Matcher     MatcherConfig `json:"matcher"`
	Interactive bool          `json:"interactive,omitempty"`
}
