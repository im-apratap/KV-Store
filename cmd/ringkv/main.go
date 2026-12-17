// Command ringkv starts a single-node key-value store TCP server backed by a WAL.
package main

import (
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/im-apratap/ringkv/internal/server"
	"github.com/im-apratap/ringkv/internal/store"
	"github.com/im-apratap/ringkv/internal/wal"
)

func main() {
	addr := flag.String("addr", ":7001", "TCP address to listen on")
	dataPath := flag.String("data", "data/node1.wal", "path to write-ahead log file")
	flag.Parse()

	if err := os.MkdirAll(filepath.Dir(*dataPath), 0o755); err != nil {
		log.Fatalf("create data directory: %v", err)
	}

	w, err := wal.Open(*dataPath)
	if err != nil {
		log.Fatalf("open wal: %v", err)
	}
	defer func() {
		if err := w.Close(); err != nil {
			log.Printf("close wal: %v", err)
		}
	}()

	s, err := store.Open(w)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	log.Printf("recovered %d key(s)", s.Len())

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen %s: %v", *addr, err)
	}
	log.Printf("ringkv listening on %s (wal: %s)", ln.Addr(), *dataPath)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Printf("shutting down")
		_ = ln.Close()
	}()

	srv := server.New(s)
	if err := srv.Serve(ln); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
