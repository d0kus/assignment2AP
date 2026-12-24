package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/d0kus/assignment2/internal/model"
)

func main() {
	const (
		goroutines           = 50
		requestsPerGoroutine = 20
	)

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < requestsPerGoroutine; i++ {
				body := fmt.Sprintf(`{"key":"g%d-k%d","value":"v%d-%d"}`, id, i, id, i)
				resp, err := client.Post(
					"http://localhost:8080/data",
					"application/json",
					strings.NewReader(body),
				)
				if err != nil {
					log.Printf("post error: %v", err)
					continue
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
		}(g)
	}

	wg.Wait()

	resp, err := client.Get("http://localhost:8080/stats")
	if err != nil {
		log.Fatalf("get stats error: %v", err)
	}
	defer resp.Body.Close()

	var stats model.StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		log.Fatalf("decode stats error: %v", err)
	}

	sent := goroutines*requestsPerGoroutine + 1
	fmt.Printf("Sent: %d (1000 POST + 1 GET /stats)\n", sent)
	fmt.Printf("Server /stats: requests=%d, keys=%d, uptime_seconds=%d\n", stats.Requests, stats.Keys, stats.UptimeSeconds)
}
