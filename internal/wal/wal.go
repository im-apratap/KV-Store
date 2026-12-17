// Package wal implements a durable, append-only write-ahead log.
//
// Each record is written as a single newline-terminated line and fsync'd before
// Append returns, ensuring committed mutations survive process crashes.
package wal

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

var (
	// ErrClosed is returned when an operation is attempted on a closed WAL.
	ErrClosed = errors.New("wal is closed")
	// ErrInvalidRecord is returned when a record contains embedded newlines.
	ErrInvalidRecord = errors.New("wal record must be a single line")
)

// WAL is an append-only, mutex-protected write-ahead log backed by an OS file.
type WAL struct {
	mu     sync.Mutex
	file   *os.File
	closed bool
}

// Open opens the WAL file at path, creating it if it does not exist.
// The file is opened read-write in append mode so Replay can read from offset 0
// while subsequent Append calls always write to the end of the file.
func Open(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("wal open %q: %w", path, err)
	}
	return &WAL{file: f}, nil
}

// Append writes record followed by a newline and calls fsync before returning.
func (w *WAL) Append(record string) error {
	if strings.ContainsAny(record, "\r\n") {
		return ErrInvalidRecord
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return ErrClosed
	}

	if _, err := w.file.Write([]byte(record + "\n")); err != nil {
		return fmt.Errorf("wal write: %w", err)
	}
	if err := w.file.Sync(); err != nil {
		return fmt.Errorf("wal fsync: %w", err)
	}
	return nil
}

// Replay reads every line from the beginning of the log and invokes apply for
// each record. A torn final line (missing trailing newline at EOF) is passed
// to apply so the caller can skip malformed records without aborting recovery.
func (w *WAL) Replay(apply func(string) error) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return ErrClosed
	}

	if _, err := w.file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("wal seek start: %w", err)
	}

	reader := bufio.NewReader(w.file)
	for {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return fmt.Errorf("wal read: %w", err)
		}

		if len(line) > 0 {
			rec := strings.TrimRight(line, "\r\n")
			if applyErr := apply(rec); applyErr != nil {
				return fmt.Errorf("wal apply: %w", applyErr)
			}
		}

		if err == io.EOF {
			break
		}
	}

	if _, err := w.file.Seek(0, io.SeekEnd); err != nil {
		return fmt.Errorf("wal seek end: %w", err)
	}
	return nil
}

// Close closes the underlying WAL file. Calling Close more than once is safe.
func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return nil
	}
	w.closed = true
	if err := w.file.Close(); err != nil {
		return fmt.Errorf("wal close: %w", err)
	}
	return nil
}
