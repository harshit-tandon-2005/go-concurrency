# Practical Go concurrency study plan (step-by-step)

Hands-on study plan to understand go-concurrency.
Each session has: **goal**, **sample problem(s)**, **expected techniques to practice**, **hints**, and **optional stretch**. Aim for ~1–3 hours per session depending on depth. Start from basics → real-world patterns → robustness (cancellation, timeouts, leaks) → debugging & performance.

Use the command to run go file using arguments: 

`go run path/to/file/main.go arg1 arg2`

---

## Week 0 — Foundation for Go Concurrency

### Session 1 — Follow the tutorial https://dev.to/souvikinator/understanding-goroutines-and-channels-in-golang-with-intuitive-visuals-16gj
### Session 2 — Follow the tutorial https://dev.to/souvikinator/generator-concurrency-pattern-in-go-a-comprehensive-guide-6om
### Session 3 — Follow the tutorial https://dev.to/souvikinator/pipeline-concurrency-pattern-in-go-a-comprehensive-visual-guide-2j0l
### Session 4 — Follow the tutorial https://dev.to/souvikinator/fan-in-fan-out-concurrency-pattern-in-go-a-comprehensive-guide-3k06

---

## Week 1 — fundamentals (sessions 1–5)

### Session 1 — Goroutines & basic channels (Goal: understand goroutine lifecycle & channel send/receive)

**Problem 1.1:** Launch 5 goroutines; each sleeps random 100–500ms then prints `id`. Ensure main waits for all.

* Techniques: `go`, `sync.WaitGroup`.
* Hint: use `WaitGroup.Add` before launching.

**Problem 1.2:** Implement a pipeline: generator → square → printer. Use channels for each stage. Close channels correctly.
* Techniques: unbuffered/buffered channel, `close`.

**Stretch:** Modify pipeline to use buffered channels and measure throughput.

---

### Session 2 — Select, timeouts, and non-blocking ops (Goal: handle multiple channels and timeouts)

**Problem 2.1:** Write a function that waits on two channels `a`, `b`. If no message within 200ms, print `"timeout"`.

* Techniques: `select`, `time.After`.
  **Problem 2.2:** Implement non-blocking send to `ch` (if full, drop message and continue).
* Techniques: `select` with default.

---

### Session 3 — Worker pool & bounded concurrency (Goal: limit parallelism)

**Problem 3.1:** Create a worker pool (N workers) that processes jobs from a channel and returns results on another channel. Submit 100 jobs.

* Techniques: channels, goroutines, `WaitGroup`, buffered channels.
  **Problem 3.2:** Implement bounded concurrency using a semaphore channel (`sem := make(chan struct{}, N)`).

**Stretch:** Allow graceful shutdown that stops accepting new jobs and waits for in-flight jobs.

---

### Session 4 — Fan-out / Fan-in (Goal: combine multiple producers and aggregate)

**Problem 4.1:** Start 3 producer goroutines emitting ints; create M consumer goroutines that process and send results to an aggregator. Aggregator sums and prints final total when producers finish.

* Techniques: fan-out/fan-in pattern, channel closing coordination.

---

### Session 5 — Mutexes, RWMutex, atomic ops (Goal: shared state safety)

**Problem 5.1:** Implement a concurrent counter incremented by 100 goroutines, 1000 increments each. Do it using:

* (a) `sync.Mutex`
* (b) `sync.RWMutex` (readers vs writers)
* (c) `sync/atomic` (`atomic.AddInt64`)
  Compare correctness & speed.
  **Problem 5.2:** Build a thread-safe map using `map + mutex` and then with `sync.Map`.

---

## Week 2 — higher-level patterns & coordination (sessions 6–10)

### Session 6 — Context, cancellation, err propagation (Goal: graceful cancellation)

**Problem 6.1:** HTTP-like fetcher: launch N concurrent fetches (simulate with sleep). If any fetch returns error, cancel all others using `context.Context`. Use `errgroup` (or implement similar).

* Techniques: `context.WithCancel`, `errgroup.Group` (or `sync/errgroup`).

---

### Session 7 — Pipelines with backpressure (Goal: avoid unbounded buffering)

**Problem 7.1:** Build multi-stage pipeline where stage 1 produces faster than stage 2 consumes. Add backpressure via a bounded channel — ensure producer blocks when full.

* Techniques: bounded buffers, measurement.

---

### Session 8 — Rate limiting & throttling (Goal: control external calls)

**Problem 8.1:** Implement a token bucket rate limiter that allows 5 requests/sec to an external API. Simulate sending 50 requests and ensure rate is honored.

* Techniques: `time.Ticker`, buffered channel as token bucket, `context` for cancellation.

---

### Session 9 — Retrying with concurrency control (Goal: robust external calls)

**Problem 9.1:** Concurrently call a flaky function (50% fail). Implement retries with exponential backoff and limit parallel retries to 10 at a time.

* Techniques: backoff (simple), semaphore, `context`.

---

### Session 10 — Combining patterns: aggregator service (Goal: small real service)

**Problem 10.1:** Simulate an API handler that, for each incoming request, concurrently calls three downstream services to build a combined result. Use timeouts (200ms each) and return partial results if some calls time out.

* Techniques: fan-out/fan-in, `errgroup` with `WithContext`, `select` for timeouts.

---

## Week 3 — advanced & robustness (sessions 11–15)

### Session 11 — Cancelling long pipelines & context propagation

**Problem 11.1:** Build a long pipeline where client cancels after 500ms; ensure all goroutines exit and resources release. Verify with `pprof` and logs.

* Techniques: `context`, `defer` cleanup.

---

### Session 12 — Goroutine leaks & detection

**Problem 12.1:** Intentionally write a leaking goroutine scenario (e.g., goroutine waiting on send to an unconsumed channel). Then fix it by adding timeouts, close handling, or context.

* Techniques: `select` default/time.After, channel closing discipline, leak patterns.

---

### Session 13 — Deadlock examples & fixes

**Problem 13.1:** Create a deadlock with two goroutines each waiting on the other via channels. Then fix with buffered channels or rearranged logic.

* Techniques: analyze goroutine waits, `go tool trace` or stack dumps.

---

### Session 14 — Coordination primitives: Cond, Once, Pool

**Problem 14.1:** Use `sync.Cond` to implement a blocking queue with producers and consumers.
**Problem 14.2:** Use `sync.Pool` for object reuse under concurrent allocation.

---

### Session 15 — Performance & profiling

**Problem 15.1:** Write a CPU-intensive concurrent program and profile with `go test -bench` and `pprof`. Identify contention hotspots (mutex, atomic) and attempt optimizations (sharding, reduce locking).

---

## Ongoing practice (daily mini tasks)

* Run `go test -race` on all your concurrent code. Fix race detector errors.
* Small kata: implement `merge` of sorted channels concurrently.
* Re-implement known concurrency problems (Dining philosophers simplified, producer/consumer) and reason when they deadlock.
* Read Go standard library code for concurrency (e.g., `net/http`, `database/sql`).

---

# Concurrency patterns in Go and when to use them

Below are practical patterns you’ll use in services, with **when** to use, **how**, and short **code snippets** or descriptions.

> I’ll abbreviate code; expand as needed when you implement.

---

## 1) Goroutines-per-task (fire-and-forget / async handling)

**Use when:** you have independent tasks (background jobs, metrics flush, push notifications).
**How:** `go doWork()` and coordinate with `WaitGroup` or context if lifecycle matters.
**Caveat:** avoid leaks—ensure goroutine exits on context done.

```go
var wg sync.WaitGroup
wg.Add(1)
go func() {
  defer wg.Done()
  doWork(ctx)
}()
wg.Wait()
```

---

## 2) Worker pool / bounded concurrency

**Use when:** many tasks (jobs) must be processed but you must limit resource usage (DB connections, outbound API calls).
**How:** N worker goroutines reading from a jobs channel. Optionally `sem := make(chan struct{}, N)` as semaphore.

---

## 3) Fan-out / Fan-in

**Use when:** you must issue many parallel subtasks and combine results (e.g., call multiple microservices concurrently for an aggregate response).
**How:** start goroutines that send to a result channel; single aggregator reads and combines. Use `errgroup` + `WithContext` to cancel others on fatal error.

---

## 4) Pipeline (staged processing)

**Use when:** data flows through multiple transformation steps (ETL, log processing). Each stage is a goroutine reading from an input channel and writing to an output channel.
**How:** chain stages and apply backpressure using bounded channels.

---

## 5) Semaphore (limiting parallel external calls)

**Use when:** you must limit concurrent external API calls (rate/connection limits).
**How:** use a buffered channel as tokens:

```go
sem := make(chan struct{}, maxConcurrent)
sem <- struct{}{} // acquire
// do work
<-sem // release
```

---

## 6) Context for cancellation / timeouts propagation

**Use when:** per-request lifetime must cancel all downstream work when client disconnects or deadline reached.
**How:** `ctx, cancel := context.WithTimeout(parent, 200*time.Millisecond)`, pass ctx to all ops. Use `select` on `ctx.Done()`.

---

## 7) Errgroup (grouped goroutines with error propagation)

**Use when:** multiple goroutines contribute to a single request and any error should cancel the rest.
**How:** `group, ctx := errgroup.WithContext(parent)`, then `group.Go(func(){...})`.

---

## 8) Retry/backoff pattern (with concurrency control)

**Use when:** transient failures in downstream services; combine with semaphore and context to avoid overwhelm.
**How:** implement capped exponential backoff + jitter.

---

## 9) Caching / read-heavy maps: sharded maps, `sync.RWMutex`, `sync.Map`

**Use when:** many reads, few writes.
**How:** Use `RWMutex` to allow parallel reads; for extremely high concurrency, use sharded maps to reduce contention.

---

## 10) Publish/subscribe (event distribution)

**Use when:** multiple components must react to events.
**How:** message broker or in-process pubsub: maintain subscriber channels and fan-out messages safely (take care closing channels on unsubscribe).

---

# Limitations, pitfalls and deadlock causes (and how to avoid them)

Understanding what can go wrong is as important as patterns.

## Common limitations & pitfalls

1. **Goroutine leaks** — goroutine remains blocked forever (waiting on channel, network, or select that never fires).
   **Avoid:** always select on `ctx.Done()` or timeouts when waiting on external events. Use deferred cleanup.

2. **Unbounded concurrency / resource exhaustion** — launching unlimited goroutines causes memory/CPU spikes.
   **Avoid:** use worker pools or semaphores.

3. **Channel misuse (closing)** — closing a channel incorrectly (close by multiple senders or closing a channel that is still being used) causes panics.
   **Avoid:** only close from sender side when no more sends will occur; consumers detect closure.

4. **Race conditions** — unsynchronized access to shared data leads to inconsistent state.
   **Avoid:** `go test -race`, use mutexes/atomic, or design lock-free patterns.

5. **High contention** — single mutex/atomic becomes hotspot.
   **Avoid:** shard state (multiple maps), reduce critical section, use `RWMutex` for read-heavy data.

6. **Deadlocks** — all goroutines waiting (e.g., circular channel waits), causing program to hang. See examples below.

---

## Deadlock patterns & examples

### Example A — WaitGroup misuse

Calling `wg.Wait()` before all `wg.Add()` calls are done can deadlock if `Add` happens after `Wait` and goroutines are waiting.

**Fix:** call `wg.Add(n)` before launching goroutines, or use a producer to increment reliably.

### Example B — Channel read/write both blocked

```go
ch := make(chan int)
ch <- 1 // deadlock: no one is receiving
```

**Fix:** start receiver first or use buffered channel `make(chan int, 1)` if appropriate.

### Example C — Circular waits

G1 waits for a value from G2; G2 waits for G1 → both blocked.

**Fix:** redesign communications, introduce timeouts, or single coordinator.

### Example D — Closing channel with active senders

If sender closes a channel while other goroutines may send → panic / crash → can cause partial deadlock or panic handling complexity.

**Fix:** define a single owner that closes channel (e.g., producer) and notify others via context.

---

## How to detect and debug deadlocks and leaks

* **`go test -race`** — catches data races.
* **`pprof` (goroutine profile)** — `go tool pprof` or `net/http/pprof` to inspect goroutine stacks and see where they’re stuck.
* **`runtime/trace` and `go tool trace`** — for scheduling/blocking analysis.
* **Stack dumps** — `kill -QUIT <pid>` prints goroutine stacks to stdout; inspect for blocked goroutines.
* **Logs & timeouts** — instrument long waits with logs showing where goroutines block.

---

# Practical recommendations / checklist for production services

1. **Always propagate `context.Context`** for per-request cancellation and timeouts.
2. **Limit concurrency** when calling downstream services (semaphore/worker pool).
3. **Prefer `errgroup`** for grouped parallel work with cancellation.
4. **Use timeouts** for any external call.
5. **Run race detector** regularly and in CI.
6. **Avoid global mutable state**; where needed, make it concurrency-safe.
7. **Monitor goroutine counts** and profile periodically (sudden growth → leaks).
8. **Design for partial failure** — return partial results, fallbacks, or cached values.
9. **Document ownership of channels** (who sends/closes) to avoid panics.

---

# Short concrete code example — fan-out/fan-in with context and errgroup

```go
import (
  "context"
  "golang.org/x/sync/errgroup"
  "time"
)

func Aggregate(ctx context.Context, ids []int) (map[int]string, error) {
  ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
  defer cancel()

  eg, ctx := errgroup.WithContext(ctx)
  out := make(chan struct{ id int; val string }, len(ids))

  for _, id := range ids {
    id := id
    eg.Go(func() error {
      // respect ctx for timeout/cancel
      val, err := fetchWithContext(ctx, id)
      if err != nil { return err }
      select {
      case out <- struct{ id int; val string }{id, val}:
        return nil
      case <-ctx.Done():
        return ctx.Err()
      }
    })
  }

  // closer goroutine
  go func() {
    _ = eg.Wait()
    close(out)
  }()

  results := map[int]string{}
  for r := range out {
    results[r.id] = r.val
  }
  if err := eg.Wait(); err != nil {
    return nil, err
  }
  return results, nil
}
```

---

If you want, I can:

* Produce ready-to-run example files for specific sessions (e.g., worker pool + tests).
* Give a one-page cheatsheet of common `select` idioms and anti-patterns.
* Walk through debugging a deadlock you paste here.

Which follow-up would help you next?
