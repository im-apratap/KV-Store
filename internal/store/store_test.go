package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/im-apratap/ringkv/internal/wal"
)

func TestSetGetDel(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "test.wal")
	w, err := wal.Open(walPath)
	if err != nil {
		t.Fatalf("wal.Open: %v", err)
	}
	defer w.Close()

	s, err := Open(w)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}

	if got := s.Len(); got != 0 {
		t.Fatalf("initial Len() = %d, want 0", got)
	}

	if _, ok := s.Get("missing"); ok {
		t.Fatalf("Get(missing) unexpectedly found")
	}

	if err := s.Set("user:1", "alice"); err != nil {
		t.Fatalf("Set(user:1): %v", err)
	}
	if err := s.Set("greeting", "hello world from ringkv"); err != nil {
		t.Fatalf("Set(greeting): %v", err)
	}

	if val, ok := s.Get("user:1"); !ok || val != "alice" {
		t.Fatalf("Get(user:1) = (%q, %v), want (%q, true)", val, ok, "alice")
	}
	if val, ok := s.Get("greeting"); !ok || val != "hello world from ringkv" {
		t.Fatalf("Get(greeting) = (%q, %v), want (%q, true)", val, ok, "hello world from ringkv")
	}
	if got := s.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}

	// Overwriting an existing key keeps Len() unchanged.
	if err := s.Set("user:1", "alice updated"); err != nil {
		t.Fatalf("Set(user:1 overwrite): %v", err)
	}
	if val, ok := s.Get("user:1"); !ok || val != "alice updated" {
		t.Fatalf("Get(user:1) = (%q, %v), want (%q, true)", val, ok, "alice updated")
	}
	if got := s.Len(); got != 2 {
		t.Fatalf("Len() after overwrite = %d, want 2", got)
	}

	if err := s.Del("user:1"); err != nil {
		t.Fatalf("Del(user:1): %v", err)
	}
	if _, ok := s.Get("user:1"); ok {
		t.Fatalf("Get(user:1) after Del unexpectedly found")
	}
	if got := s.Len(); got != 1 {
		t.Fatalf("Len() after Del = %d, want 1", got)
	}
}

func TestRecovery(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "recover.wal")

	w1, err := wal.Open(walPath)
	if err != nil {
		t.Fatalf("wal.Open #1: %v", err)
	}
	s1, err := Open(w1)
	if err != nil {
		t.Fatalf("store.Open #1: %v", err)
	}

	if err := s1.Set("k1", "v1"); err != nil {
		t.Fatalf("Set(k1): %v", err)
	}
	if err := s1.Set("k2", "value with spaces"); err != nil {
		t.Fatalf("Set(k2): %v", err)
	}
	if err := s1.Set("k3", "to-be-deleted"); err != nil {
		t.Fatalf("Set(k3): %v", err)
	}
	if err := s1.Del("k3"); err != nil {
		t.Fatalf("Del(k3): %v", err)
	}
	if err := w1.Close(); err != nil {
		t.Fatalf("wal.Close #1: %v", err)
	}

	w2, err := wal.Open(walPath)
	if err != nil {
		t.Fatalf("wal.Open #2: %v", err)
	}
	defer w2.Close()

	s2, err := Open(w2)
	if err != nil {
		t.Fatalf("store.Open #2: %v", err)
	}

	if got := s2.Len(); got != 2 {
		t.Fatalf("recovered Len() = %d, want 2", got)
	}
	if val, ok := s2.Get("k1"); !ok || val != "v1" {
		t.Fatalf("Get(k1) = (%q, %v), want (%q, true)", val, ok, "v1")
	}
	if val, ok := s2.Get("k2"); !ok || val != "value with spaces" {
		t.Fatalf("Get(k2) = (%q, %v), want (%q, true)", val, ok, "value with spaces")
	}
	if _, ok := s2.Get("k3"); ok {
		t.Fatalf("deleted key k3 reappeared after recovery")
	}
}

func TestRecoverySkipsMalformedRecords(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "torn.wal")
	content := "" +
		"SET good value one\n" +
		"SET onlykey\n" +
		"SET emptyval \n" +
		"DEL\n" +
		"DEL a b\n" +
		"GARBAGE record\n" +
		"\n" +
		"SET torn" // simulated torn final line without newline
	if err := os.WriteFile(walPath, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	w, err := wal.Open(walPath)
	if err != nil {
		t.Fatalf("wal.Open: %v", err)
	}
	defer w.Close()

	s, err := Open(w)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}

	if got := s.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}
	if val, ok := s.Get("good"); !ok || val != "value one" {
		t.Fatalf("Get(good) = (%q, %v), want (%q, true)", val, ok, "value one")
	}
}
