package service

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"sync"
	"syscall"
	"time"

	"com.tomerab1.mclawdog/internal/matcher"
	"com.tomerab1.mclawdog/internal/models"
	"com.tomerab1.mclawdog/internal/runner"
	"com.tomerab1.mclawdog/internal/storage"
	"github.com/google/uuid"
)

type SessionService struct {
	sessionStore storage.SessionStore
	logStore     storage.LogStore
	runner       runner.Runner
	ptyRunner    runner.Runner
	logger       *slog.Logger
	broker       *LogBroker
	stdinMu      sync.RWMutex
	stdinMap     map[string]io.WriteCloser
}

func NewSessionService(
	sessionStore storage.SessionStore,
	logStore storage.LogStore,
	runner runner.Runner,
	ptyRunner runner.Runner,
	logger *slog.Logger,
	broker *LogBroker,
) *SessionService {
	return &SessionService{
		sessionStore: sessionStore,
		logStore:     logStore,
		runner:       runner,
		ptyRunner:    ptyRunner,
		logger:       logger,
		broker:       broker,
		stdinMap:     make(map[string]io.WriteCloser),
	}
}

func buildMatcher(sessionID string, cfg models.MatcherConfig) matcher.Matcher {
	switch cfg.Type {
	case "boundary":
		if cfg.Pattern != "" {
			if re, err := regexp.Compile(cfg.Pattern); err == nil {
				return matcher.NewBoundaryMatcher(sessionID, re)
			}
		}
		return matcher.NewSimpleMatcher(sessionID)
	default:
		return matcher.NewSimpleMatcher(sessionID)
	}
}

func (s *SessionService) Create(command string, dir string, matcherCfg models.MatcherConfig, interactive bool) (*models.Session, error) {
	if matcherCfg.Type == "" {
		matcherCfg.Type = "simple"
	}

	session := models.Session{
		ID:          uuid.NewString(),
		Command:     command,
		StartedAt:   time.Now(),
		Matcher:     matcherCfg,
		Interactive: interactive,
	}

	r := s.runner
	if interactive {
		r = s.ptyRunner
	}

	pid, stdin, lines, result, err := r.Run(command, dir)
	if err != nil {
		return nil, fmt.Errorf("failed to start command: %w", err)
	}

	session.PID = pid

	s.stdinMu.Lock()
	s.stdinMap[session.ID] = stdin
	s.stdinMu.Unlock()

	if err := s.sessionStore.SaveSession(session); err != nil {
		return nil, fmt.Errorf("failed to save session: %w", err)
	}

	go s.ingest(session.ID, session.Matcher, lines, result)

	return &session, nil
}

func (s *SessionService) GetByID(id string) (*models.Session, error) {
	return s.sessionStore.GetSession(id)
}

func (s *SessionService) List() ([]models.Session, error) {
	return s.sessionStore.GetSessions()
}

func (s *SessionService) End(id string) (*models.Session, error) {
	session, err := s.sessionStore.GetSession(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	now := time.Now()
	session.EndedAt = &now

	if err := s.sessionStore.SaveSession(*session); err != nil {
		return nil, fmt.Errorf("failed to save session: %w", err)
	}

	return session, nil
}

func (s *SessionService) Delete(id string) error {
	if err := s.sessionStore.DeleteSession(id); err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}

func (s *SessionService) Kill(id string) (*models.Session, error) {
	session, err := s.sessionStore.GetSession(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	if session.EndedAt != nil {
		return session, nil
	}

	s.closeStdin(id)

	proc, err := os.FindProcess(session.PID)
	if err == nil {
		if err := proc.Signal(syscall.SIGTERM); err != nil {
			s.logger.Warn("SIGTERM failed, trying SIGKILL", "pid", session.PID, "err", err)
			_ = proc.Signal(syscall.SIGKILL)
		}
	}

	now := time.Now()
	session.EndedAt = &now
	if err := s.sessionStore.SaveSession(*session); err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	return session, nil
}

func (s *SessionService) GetLogs(sessionID string, search string, limit int) ([]models.LogEntry, error) {
	return s.logStore.GetLogs(sessionID, search, limit)
}

func (s *SessionService) Broker() *LogBroker {
	return s.broker
}

func (s *SessionService) WriteStdin(sessionID string, data []byte) error {
	s.stdinMu.RLock()
	w, ok := s.stdinMap[sessionID]
	s.stdinMu.RUnlock()

	if !ok {
		return fmt.Errorf("no stdin available for session %s", sessionID)
	}

	_, err := w.Write(data)
	return err
}

func (s *SessionService) closeStdin(sessionID string) {
	s.stdinMu.Lock()
	if w, ok := s.stdinMap[sessionID]; ok {
		w.Close()
		delete(s.stdinMap, sessionID)
	}
	s.stdinMu.Unlock()
}

func (s *SessionService) ingest(sessionID string, matcherCfg models.MatcherConfig, lines <-chan runner.Line, result <-chan runner.Result) {
	m := buildMatcher(sessionID, matcherCfg)

	for line := range lines {
		entry := m.Feed(line.Text, line.Level)
		if entry != nil {
			if err := s.logStore.SaveLog(*entry); err != nil {
				s.logger.Error("failed to save log entry", "sessionID", sessionID, "err", err)
			}
			s.broker.Publish(sessionID, *entry)
		}
	}

	if entry := m.Flush(); entry != nil {
		if err := s.logStore.SaveLog(*entry); err != nil {
			s.logger.Error("failed to save final log entry", "sessionID", sessionID, "err", err)
		}
		s.broker.Publish(sessionID, *entry)
	}

	res := <-result
	s.closeStdin(sessionID)

	if res.Err != nil {
		s.logger.Warn("command exited with error", "sessionID", sessionID, "exitCode", res.ExitCode, "err", res.Err)
	}

	now := time.Now()
	session, err := s.sessionStore.GetSession(sessionID)
	if err != nil {
		s.logger.Error("failed to get session for completion update", "sessionID", sessionID, "err", err)
		return
	}

	if session.EndedAt == nil {
		session.EndedAt = &now
		if err := s.sessionStore.SaveSession(*session); err != nil {
			s.logger.Error("failed to update session end time", "sessionID", sessionID, "err", err)
		}
	}
}
