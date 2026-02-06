package storage

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"com.tomerab1.mclawdog/internal/models"
	"github.com/dgraph-io/badger/v4"
)

const DefaultTTL = 7 * 24 * time.Hour

type BadgerStore struct {
	db  *badger.DB
	ttl time.Duration
}

func New(path string) (*BadgerStore, error) {
	return NewWithTTL(path, DefaultTTL)
}

func NewWithTTL(path string, ttl time.Duration) (*BadgerStore, error) {
	opts := badger.DefaultOptions(path)
	opts.Logger = nil

	db, err := badger.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to open badger db: %w", err)
	}

	return &BadgerStore{db: db, ttl: ttl}, nil
}

func (s *BadgerStore) Close() error {
	return s.db.Close()
}

// SaveLog stores a log entry
func (s *BadgerStore) SaveLog(entry models.LogEntry) error {
	return s.db.Update(func(txn *badger.Txn) error {
		data, err := json.Marshal(entry)
		if err != nil {
			return err
		}
		// Key format: logs:{sessionId}:{timestamp}:{id}
		key := fmt.Sprintf("logs:%s:%d:%s", entry.SessionID, entry.Timestamp.UnixNano(), entry.ID)
		return txn.Set([]byte(key), data)
	})
}

// SaveSession stores a session
func (s *BadgerStore) SaveSession(session models.Session) error {
	return s.db.Update(func(txn *badger.Txn) error {
		data, err := json.Marshal(session)
		if err != nil {
			return err
		}
		key := fmt.Sprintf("sessions:%s", session.ID)
		return txn.Set([]byte(key), data)
	})
}

// SaveSessionWithTTL stores a session with a TTL for automatic expiry
func (s *BadgerStore) SaveSessionWithTTL(session models.Session, ttl time.Duration) error {
	return s.db.Update(func(txn *badger.Txn) error {
		data, err := json.Marshal(session)
		if err != nil {
			return err
		}
		key := fmt.Sprintf("sessions:%s", session.ID)
		e := badger.NewEntry([]byte(key), data).WithTTL(ttl)
		return txn.SetEntry(e)
	})
}

// DeleteSession removes a session and its logs from the store
func (s *BadgerStore) DeleteSession(id string) error {
	return s.db.Update(func(txn *badger.Txn) error {
		// Delete the session key
		sessionKey := fmt.Sprintf("sessions:%s", id)
		if err := txn.Delete([]byte(sessionKey)); err != nil && err != badger.ErrKeyNotFound {
			return err
		}

		// Delete all log entries for this session
		logPrefix := fmt.Sprintf("logs:%s:", id)
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = false
		opts.Prefix = []byte(logPrefix)
		it := txn.NewIterator(opts)
		defer it.Close()

		for it.Rewind(); it.Valid(); it.Next() {
			if err := txn.Delete(it.Item().KeyCopy(nil)); err != nil {
				return err
			}
		}
		return nil
	})
}

// GetSession retrieves a session by ID
func (s *BadgerStore) GetSession(id string) (*models.Session, error) {
	var session models.Session
	err := s.db.View(func(txn *badger.Txn) error {
		key := fmt.Sprintf("sessions:%s", id)
		item, err := txn.Get([]byte(key))
		if err != nil {
			return err
		}
		return item.Value(func(val []byte) error {
			return json.Unmarshal(val, &session)
		})
	})
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// GetSessions returns all sessions
func (s *BadgerStore) GetSessions() ([]models.Session, error) {
	var sessions []models.Session
	err := s.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.Prefix = []byte("sessions:")
		it := txn.NewIterator(opts)
		defer it.Close()

		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			err := item.Value(func(val []byte) error {
				var session models.Session
				if err := json.Unmarshal(val, &session); err != nil {
					return err
				}
				sessions = append(sessions, session)
				return nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	return sessions, err
}

// GetLogs retrieves logs for a session with optional search
func (s *BadgerStore) GetLogs(sessionID string, search string, limit int) ([]models.LogEntry, error) {
	var logs []models.LogEntry
	err := s.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		prefix := fmt.Sprintf("logs:%s:", sessionID)
		opts.Prefix = []byte(prefix)
		it := txn.NewIterator(opts)
		defer it.Close()

		for it.Rewind(); it.Valid(); it.Next() {
			if limit > 0 && len(logs) >= limit {
				break
			}
			item := it.Item()
			err := item.Value(func(val []byte) error {
				var entry models.LogEntry
				if err := json.Unmarshal(val, &entry); err != nil {
					return err
				}
				// Filter by search term if provided
				if search == "" || strings.Contains(strings.ToLower(entry.Message), strings.ToLower(search)) {
					logs = append(logs, entry)
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	return logs, err
}

// SearchLogs searches across all sessions
func (s *BadgerStore) SearchLogs(query string, since time.Time, limit int) ([]models.LogEntry, error) {
	var logs []models.LogEntry
	err := s.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.Prefix = []byte("logs:")
		it := txn.NewIterator(opts)
		defer it.Close()

		for it.Rewind(); it.Valid(); it.Next() {
			if limit > 0 && len(logs) >= limit {
				break
			}
			item := it.Item()
			err := item.Value(func(val []byte) error {
				var entry models.LogEntry
				if err := json.Unmarshal(val, &entry); err != nil {
					return err
				}
				if entry.Timestamp.Before(since) {
					return nil
				}
				if query == "" || strings.Contains(strings.ToLower(entry.Message), strings.ToLower(query)) {
					logs = append(logs, entry)
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	return logs, err
}
