ADDR ?= 127.0.0.1:7001
LISTEN ?= :7001
DATA ?= data/node1.wal
WORKERS ?= 8
OPS ?= 5000
KEYSPACE ?= 1000

.PHONY: build vet test run bench

build:
	go build -o ringkv ./cmd/ringkv
	go build -o bench ./cmd/bench

vet:
	go vet ./...

test:
	go test -v ./...

run:
	go run ./cmd/ringkv -addr $(LISTEN) -data $(DATA)

bench:
	go run ./cmd/bench -addr $(ADDR) -workers $(WORKERS) -ops $(OPS) -keyspace $(KEYSPACE)
