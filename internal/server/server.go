// Package server implements ringkv's line-based TCP protocol.
package server

import (
	"bufio"
	"errors"
	"io"
	"net"
	"strings"

	"github.com/im-apratap/ringkv/internal/store"
)

// Server handles concurrent client connections over a line-based TCP protocol.
type Server struct {
	store *store.Store
}

// New returns a Server backed by s.
func New(s *store.Store) *Server {
	return &Server{store: s}
}

// ListenAndServe binds a TCP listener on addr and serves incoming connections.
func (s *Server) ListenAndServe(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	return s.Serve(ln)
}

// Serve accepts connections on ln, spawning one goroutine per connection.
// It returns nil when ln is closed cleanly.
func (s *Server) Serve(ln net.Listener) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return
		}
		if err == io.EOF && len(line) == 0 {
			return
		}

		req := strings.TrimRight(line, "\r\n")
		resp := s.dispatch(req)

		if _, werr := writer.WriteString(resp + "\n"); werr != nil {
			return
		}
		if ferr := writer.Flush(); ferr != nil {
			return
		}

		if err == io.EOF {
			return
		}
	}
}

func (s *Server) dispatch(line string) string {
	if line == "" {
		return "ERR empty command"
	}

	cmd, rest, hasArgs := strings.Cut(line, " ")
	cmd = strings.ToUpper(cmd)

	// TODO(phase2): Before hitting the local store for key-scoped commands
	// (SET, GET, DEL), route via ring.Lookup(key) to determine the owning node.
	// If another node owns the key, forward the command to that node over TCP
	// and return its response.
	switch cmd {
	case "PING":
		if hasArgs {
			return "ERR usage: PING"
		}
		return "PONG"

	case "SET":
		if !hasArgs {
			return "ERR usage: SET <key> <value>"
		}
		key, value, ok := strings.Cut(rest, " ")
		if !ok || key == "" || value == "" {
			return "ERR usage: SET <key> <value>"
		}
		if err := s.store.Set(key, value); err != nil {
			return "ERR " + err.Error()
		}
		return "OK"

	case "GET":
		if !hasArgs || rest == "" || strings.ContainsAny(rest, " \t") {
			return "ERR usage: GET <key>"
		}
		val, ok := s.store.Get(rest)
		if !ok {
			return "NOT_FOUND"
		}
		return val

	case "DEL":
		if !hasArgs || rest == "" || strings.ContainsAny(rest, " \t") {
			return "ERR usage: DEL <key>"
		}
		if err := s.store.Del(rest); err != nil {
			return "ERR " + err.Error()
		}
		return "OK"

	default:
		return "ERR unknown command: " + cmd
	}
}
