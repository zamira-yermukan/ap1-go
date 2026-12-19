# Week 3: Concurrency in Go

## Run results

### Correct versions with the race detector

Command: `go run -race .`

    sequential: 325
    channels: 325 <nil>
    mutex: 325
    all equal: true

### Intentionally unsafe counter

Command: `go run -race . -mode=racy`

    WARNING: DATA RACE
    racy: 284
    Found 2 data race(s)
    exit status 66

### Cancellation

Command: `go run . -mode=cancel`

    counted before stop: true
    error: context canceled
    all workers exited: true

Channels let goroutines send jobs and results to each other. A mutex protects shared data when several workers update the same counter. In `CountMutex`, `mu.Lock()` and `mu.Unlock()` protect `total++`. Workers learn to stop when their `select` receives a signal from `ctx.Done()`.