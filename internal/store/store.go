// Package store implements a concurrency-safe in-memory key-value store backed
// by a write-ahead log.
//
// Durability invariant: every mutation (Set, Del) is appended to the WAL and
// fsync'd BEFORE the in-memory map is modified, while holding the write lock so
// log order always matches memory state.
package store

import (
	"errors"
	"strings"
	"sync"

	"github.com/im-apratap/ringkv/internal/wal"
)

var (
	// ErrNilWAL is returned when Open is given a nil WAL.
	ErrNilWAL = errors.New("wal must not be nil")
	// ErrInvalidKey is returned when a key is empty or contains whitespace.
	ErrInvalidKey = errors.New("key must be non-empty and contain no whitespace")
	// ErrInvalidValue is returned when a value is empty or contains newlines.
	ErrInvalidValue = errors.New("value must be non-empty and contain no newlines")
)

// Store is an in-memory map guarded by sync.RWMutex and backed by a WAL.
type Store struct {
	mu   sync.RWMutex
	data map[string]string
	wal  *wal.WAL
}

// Open rebuilds store state by replaying w from the start.
// Malformed or torn records (for example "SET key" with no value) are skipped.
func Open(w *wal.WAL) (*Store, error) {
	if w == nil {
		return nil, ErrNilWAL
	}

	s := &Store{
		data: make(map[string]string),
		wal:  w,
	}

	err := w.Replay(func(rec string) error {
		s.applyRecord(rec)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

// applyRecord parses a single WAL line and mutates s.data if well-formed.
// Malformed/torn records are silently ignored.
func (s *Store) applyRecord(rec string) {
	if rec == "" {
		return
	}

	op, rest, hasArgs := strings.Cut(rec, " ")
	if !hasArgs {
		return
	}

	switch op {
	case "SET":
		key, value, ok := strings.Cut(rest, " ")
		if !ok || !validKey(key) || value == "" {
			return
		}
		s.data[key] = value
	case "DEL":
		if !validKey(rest) {
			return
		}
		delete(s.data, rest)
	}
}

// Set persists "SET <key> <value>" to the WAL before updating memory.
// Values may contain spaces, but not CR/LF characters.
func (s *Store) Set(key, value string) error {
	if !validKey(key) {
		return ErrInvalidKey
	}
	if value == "" || strings.ContainsAny(value, "\r\n") {
		return ErrInvalidValue
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.wal.Append("SET " + key + " " + value); err != nil {
		return err
	}
	s.data[key] = value
	return nil
}

// Get returns the value associated with key and whether it was found.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	val, ok := s.data[key]
	return val, ok
}

// Del persists "DEL <key>" to the WAL before removing key from memory.
func (s *Store) Del(key string) error {
	if !validKey(key) {
		return ErrInvalidKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.wal.Append("DEL " + key); err != nil {
		return err
	}
	delete(s.data, key)
	return nil
}

// Len returns the current number of live keys in memory.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.data)
}

func validKey(key string) bool {
	return key != "" && !strings.ContainsAny(key, " \t\r\n")
}
