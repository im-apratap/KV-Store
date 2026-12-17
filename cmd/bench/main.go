// Command bench is a concurrent TCP load generator for ringkv.
// It runs a 50/50 SET/GET mix over random keys and reports throughput and latency percentiles.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
)

type workerResult struct {
	latencies []time.Duration
	errors    int
}

func main() {
	addr := flag.String("addr", "127.0.0.1:7001", "target ringkv TCP address")
	workers := flag.Int("workers", 8, "number of concurrent client workers")
	ops := flag.Int("ops", 5000, "total number of operations across all workers")
	keyspace := flag.Int("keyspace", 1000, "number of distinct keys to sample from")
	flag.Parse()

	if *workers <= 0 || *ops <= 0 || *keyspace <= 0 {
		log.Fatalf("workers, ops, and keyspace must all be positive")
	}

	results := make([]workerResult, *workers)
	baseOps := *ops / *workers
	remainder := *ops % *workers

	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < *workers; i++ {
		workerOps := baseOps
		if i < remainder {
			workerOps++
		}
		if workerOps == 0 {
			continue
		}

		wg.Add(1)
		go func(id, n int) {
			defer wg.Done()
			results[id] = runWorker(id, *addr, n, *keyspace)
		}(i, workerOps)
	}

	wg.Wait()
	elapsed := time.Since(start)

	latencies := make([]time.Duration, 0, *ops)
	totalErrors := 0
	for _, r := range results {
		latencies = append(latencies, r.latencies...)
		totalErrors += r.errors
	}

	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	totalOps := len(latencies)
	throughput := 0.0
	if elapsed > 0 {
		throughput = float64(totalOps) / elapsed.Seconds()
	}

	fmt.Printf("ops:        %d\n", totalOps)
	fmt.Printf("errors:     %d\n", totalErrors)
	fmt.Printf("elapsed:    %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("throughput: %.2f ops/s\n", throughput)
	fmt.Printf("p50:        %s\n", percentile(latencies, 50))
	fmt.Printf("p95:        %s\n", percentile(latencies, 95))
	fmt.Printf("p99:        %s\n", percentile(latencies, 99))
}

func runWorker(id int, addr string, n, keyspace int) workerResult {
	res := workerResult{
		latencies: make([]time.Duration, 0, n),
	}

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		res.errors = n
		return res
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)
	rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)*1000003))

	for i := 0; i < n; i++ {
		keyIdx := rng.Intn(keyspace)
		var cmd string
		if rng.Intn(2) == 0 {
			cmd = fmt.Sprintf("SET key:%d val-%d-%d\n", keyIdx, id, i)
		} else {
			cmd = fmt.Sprintf("GET key:%d\n", keyIdx)
		}

		opStart := time.Now()
		if _, err := writer.WriteString(cmd); err != nil {
			res.errors += n - i
			return res
		}
		if err := writer.Flush(); err != nil {
			res.errors += n - i
			return res
		}
		resp, err := reader.ReadString('\n')
		if err != nil {
			res.errors += n - i
			return res
		}
		res.latencies = append(res.latencies, time.Since(opStart))

		if strings.HasPrefix(resp, "ERR ") {
			res.errors++
		}
	}

	return res
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil((p/100.0)*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
