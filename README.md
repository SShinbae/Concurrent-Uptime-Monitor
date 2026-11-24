# Concurrent Uptime Monitor

A small Go CLI that repeatedly checks HTTP endpoints and prints each result as it arrives. It uses only the Go standard library.

## Run it

With Go 1.20 or newer installed, run this from the project directory.

```sh
go run . -interval 5s -timeout 2s https://go.dev https://example.com
```

Each URL gets an immediate GET request, then a five-second pause after each result. The defaults are a ten-second pause and a three-second timeout. The monitor follows redirects and prints `UP` for a final 2xx response. Other status codes, connection errors, and timeouts print `DOWN`. Latency measures time to the response headers or error. Press **Ctrl+C** to stop.

## Follow one check through the code

1. **Goroutines** — In `monitor`, each `go func(target string)` starts an independent loop. A slow URL can have a request in flight while a faster URL completes several checks.
2. **Channels** — Each worker sends a `result` through the same channel. The `for r := range` loop in `main` receives whichever result is ready and owns all terminal output.
3. **Contexts** — `check` creates a child context with a deadline for one request. A timeout ends that request and the worker can try again. Ctrl+C cancels the parent context, which interrupts requests and wakes workers waiting to send or sleep.
4. **Shutdown** — A `sync.WaitGroup` tracks the workers. Once every sender has returned, a final goroutine closes the channel so the printer's range loop finishes.

## Practice

```sh
go test -race -v ./...
```

The tests simulate HTTP responses locally. Read `TestWorkersCheckConcurrentlyAndStop` and predict what happens if the first worker runs synchronously. Then read `TestTimeoutThenRecovery` to see why a deadline belongs to one request.

For a small extension, print a running uptime percentage for each URL. Keep the counts in the goroutine that receives results. Why can that goroutine update a map without a mutex?
