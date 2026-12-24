# Assignment 2 – Concurrent Web Server

An in-memory key–value HTTP server written with the Go standard library only (`net/http`, `sync`, `sync/atomic`, `encoding/json`, `os/signal`, `context`).

## Project Structure

```
assignment2/
├── go.mod
├── main.go                 # wires store, worker, server; handles SIGINT/SIGTERM graceful shutdown
├── internal/
│   ├── model/model.go      # JSON request/response structs (Pair, StatsResponse, ErrorResponse, DeleteResponse)
│   ├── store/store.go      # generic thread-safe Store[K comparable, V any] with sync.RWMutex
│   ├── server/server.go    # HTTP routes, JSON handlers, atomic request counter middleware
│   └── worker/worker.go    # background stats logger (5s time.Ticker + stop/done channels)
├── cmd/load/main.go        # concurrent load generator (50 goroutines x 20 POST /data + GET /stats)
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## How to Run

Start the server (listens on `:8080`):

```bash
go run .
```

Start with the Go race detector enabled (on Windows requires GCC and `CGO_ENABLED=1`):

```powershell
$env:CGO_ENABLED="1"
go run -race .
```

Run the load generator in a second terminal while the server is running:

```bash
go run ./cmd/load
```

Stop the server cleanly with `Ctrl+C` (`SIGINT`) or `SIGTERM`.

## Sample `curl` Session (All Endpoints)

```bash
# H1: Store a key-value pair (201 Created)
$ curl -i -X POST http://localhost:8080/data -d '{"key":"k1","value":"v1"}'
HTTP/1.1 201 Created
Content-Type: application/json
{"key":"k1","value":"v1"}

# H1: Missing field -> 400 Bad Request
$ curl -i -X POST http://localhost:8080/data -d '{"key":"k2"}'
HTTP/1.1 400 Bad Request
Content-Type: application/json
{"error":"Keys and values are required"}

# H1: Invalid JSON -> 400 Bad Request
$ curl -i -X POST http://localhost:8080/data -d '{bad json'
HTTP/1.1 400 Bad Request
Content-Type: application/json
{"error":"Invalid JSON"}

# H2: Get all stored pairs (200 OK)
$ curl -i http://localhost:8080/data
HTTP/1.1 200 OK
Content-Type: application/json
{"k1":"v1"}

# H3: Get a single key (200 OK / 404 Not Found)
$ curl -i http://localhost:8080/data/k1
HTTP/1.1 200 OK
Content-Type: application/json
{"key":"k1","value":"v1"}

$ curl -i http://localhost:8080/data/k9
HTTP/1.1 404 Not Found
Content-Type: application/json
{"error":"key k9 not found"}

# H4: Delete a key (200 OK / 404 Not Found)
$ curl -i -X DELETE http://localhost:8080/data/k1
HTTP/1.1 200 OK
Content-Type: application/json
{"deleted":"k1"}

$ curl -i -X DELETE http://localhost:8080/data/k9
HTTP/1.1 404 Not Found
Content-Type: application/json
{"error":"key k9 not found"}

# H6: Wrong method (405) and unknown path (404)
$ curl -i -X PUT http://localhost:8080/data
HTTP/1.1 405 Method Not Allowed

$ curl -i http://localhost:8080/unknown
HTTP/1.1 404 Not Found

# H5: Server statistics (all requests counted, including 400/404/405)
$ curl -i http://localhost:8080/stats
HTTP/1.1 200 OK
Content-Type: application/json
{"requests":11,"keys":0,"uptime_seconds":1}
```

## Race Detector Testing (C4)

To verify there are no data races under concurrent access:

1. Started the server with the race detector enabled (`CGO_ENABLED=1 go run -race .` / `go build -race`).
2. Sent parallel requests using both parallel `curl` calls and the load generator (`go run ./cmd/load`, which launches 50 goroutines sending 20 `POST /data` requests each, followed by `GET /stats`).
3. Verified output:
   - `Sent: 1001 (1000 POST + 1 GET /stats)`
   - `Server /stats: requests=1001, keys=1000, uptime_seconds=1`
   - The race detector reported **0 data races** and no warnings on stderr.
