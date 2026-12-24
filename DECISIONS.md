# Design Decisions & Race Experiment

## 1. Race Experiment

| Version | Requests sent | `/stats` reports | What `-race` or the program printed |
| --- | --- | --- | --- |
| 1 · final code | 1001 (1000 POST + 1 GET `/stats`) | `requests=1001, keys=1000` | No warnings or data races; clean execution under `-race` |
| 2 · counter not protected (`s.requests++` without `atomic.Int64`) | 1001 | Without `-race`: `requests=1000` (sometimes matches, sometimes loses increments). Under `-race`: crashed before `/stats` | Race detector triggered immediately on concurrent `s.requests++` in `internal/server/server.go` (`ThreadSanitizer` aborted the server on Windows Go 1.27) |
| 3 · store not protected (`Store` without `sync.RWMutex`) | 1001 | N/A (server crashed mid-run) | `fatal error: concurrent map writes` in `internal/store.(*Store[...]).Set` (`internal/store/store.go:19`); under `-race`, ThreadSanitizer also caught the race immediately |

In version 1 (`internal/server/server.go` using `atomic.Int64` and `internal/store/store.go` using `sync.RWMutex`), all 1001 requests were counted accurately (`requests=1001`, `keys=1000`) with zero race warnings. In version 2, when running without `-race`, the count could still come out equal to the expected number (1000/1000 in one run), even though a data race was present and caught under `-race`. That happens because `s.requests++` is a non-atomic read-modify-write sequence: if two goroutines happen not to overlap in that tiny window during a given run, no increment is lost, yet the unsynchronized concurrent writes still constitute a data race that can silently lose updates under different timing or CPU load. In version 3, removing `sync.RWMutex` caused Go's runtime map guard to crash the server with `fatal error: concurrent map writes` inside `Store.Set`.

## 2. `RLock` vs `Lock` and Why `Snapshot` Returns a Copy

In `internal/store/store.go`, `Store[K, V]` uses `sync.RWMutex`: write methods `Set` and `Delete` acquire an exclusive lock (`s.mu.Lock()` / `defer s.mu.Unlock()`), while read-only methods `Get`, `Snapshot`, and `Len` acquire a shared read lock (`s.mu.RLock()` / `defer s.mu.RUnlock()`). Using `RLock` allows multiple HTTP handler goroutines to read keys or stats concurrently without blocking each other, while still preventing any reader from running during a map mutation. If `Snapshot()` returned `s.data` directly instead of allocating a new map and copying all entries, the caller (`handleGetAllData` in `internal/server/server.go`) would iterate over the internal map inside `json.NewEncoder(w).Encode(data)` *after* `s.mu.RUnlock()` had already released the lock. Because Go maps are reference types, any concurrent `POST /data` or `DELETE /data/{key}` modifying `s.data` at that moment would cause a data race and crash the server with `fatal error: concurrent map iteration and map write`.

## 3. Worker Shutdown and Waiting in `main`

In `internal/worker/worker.go`, `Worker` holds two unbuffered signal channels: `stop chan struct{}` and `done chan struct{}`. When `main.go` catches `SIGINT` or `SIGTERM` via `signal.NotifyContext`, it calls `w.Stop()`, which closes `w.stop`. Inside the background goroutine started by `w.Start()`, the `select` loop wakes up on `case <-w.stop`, prints `"worker stopped"`, and returns; its deferred calls stop the `time.Ticker` (`defer ticker.Stop()`) and close `w.done` (`defer close(w.done)`). `w.Stop()` blocks on `<-w.done` until `w.done` is closed, guaranteeing that `main` knows the worker goroutine has completely exited. If `main` did not wait on `w.done`, the process could exit before the worker finishes its last iteration, stops the ticker, or prints its shutdown message.

## 4. Change Request: Counting `4xx` Responses in `/stats` (Design Only)

To track `4xx` responses without modifying the current code, I would add a second atomic counter `clientErrors atomic.Int64` to `Server` in `internal/server/server.go` and a `ClientErrors int64` field (`json:"client_errors"`) to `model.StatsResponse` in `internal/model/model.go`. Inside the `Handler()` middleware in `internal/server/server.go`, I would wrap `http.ResponseWriter` in a small `statusRecorder` struct (defaulting `status` to `http.StatusOK` and overriding `WriteHeader(code int)` to record `code` before forwarding to the underlying `ResponseWriter`). After `s.mux.ServeHTTP(rec, r)` returns, the middleware checks `if rec.status >= 400 && rec.status < 500` and increments `s.clientErrors.Add(1)` (which covers `400`, `404`, and `405` from both handlers and `ServeMux`). The new counter is protected from data races by `sync/atomic` (`atomic.Int64`), matching `s.requests` so increments and reads (`s.clientErrors.Load()` in `handleStats`) are thread-safe without needing a mutex.

## 5. Checkpoint
