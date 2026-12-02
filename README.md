# Concurrent Uptime Monitor

A small Go CLI that repeatedly checks HTTP endpoints and prints each result as it arrives. It uses only the Go standard library.

![Monitor reporting port 8001 DOWN, then UP, then the final uptime summary](demo/demo.gif)

## Run it

With Go 1.20 or newer installed, run this from the project directory.

```sh
go run . -interval 5s -timeout 2s https://go.dev https://example.com
```

Each URL gets an immediate GET request, then a five-second pause after each result. The defaults are a ten-second pause and a three-second timeout. The monitor follows redirects and prints `UP` for a final 2xx response. Other status codes, connection errors, and timeouts print `DOWN`. Latency measures time to the response headers or error. Press **Ctrl+C** to stop.

## How periodic monitoring works

```mermaid
flowchart LR
    A["Worker goroutine<br/>localhost:8000"] -->|"check result"| C["Shared results channel"]
    B["Worker goroutine<br/>localhost:8001"] -->|"check result"| C
    C -->|"receive one result"| M["main goroutine"]
    M --> S["Update per-URL counts<br/>and print status"]
```

Each URL has its own worker, so a slow endpoint can have a request in flight while another worker finishes a check. Workers send results as they finish. Only the main goroutine updates the per-URL counts, so the map needs no mutex.

Each request gets its own deadline. If it expires, the worker reports the timeout and can try again. Pressing **Ctrl+C** cancels the shared parent context. Once every worker exits, `workers.Wait()` returns and the monitor closes the results channel. The receive loop in `main` finishes and prints the final uptime summary.

## Practice

```sh
go test -race -v ./...
```

The tests simulate HTTP responses locally. Read `TestWorkersCheckConcurrentlyAndStop` and predict what happens if the first worker runs synchronously. Then read `TestTimeoutThenRecovery` to see why a deadline belongs to one request.
