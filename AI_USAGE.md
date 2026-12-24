# AI Usage

- **Tool:** Google Antigravity (Gemini)
- **What it was used for:**
  - Explaining Go concurrency concepts from Lecture 3 (`defer`, goroutines, `sync.WaitGroup`, channels, `select`, `sync.Mutex` / `sync.RWMutex`, data races) and `net/http` patterns (`http.ServeMux`, `r.PathValue`, `signal.NotifyContext`, `http.Server.Shutdown`).
  - Reviewing my own code step by step (`internal/store/store.go`, `internal/model/model.go`, `internal/server/server.go`, `internal/worker/worker.go`, `main.go`) for bugs, edge cases, and `go vet` / `gofmt` compliance.
