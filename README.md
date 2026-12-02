# gopher-gauntlet

> A progressive, test-verified Go training arena — from `var` and `iota` to `iter.Seq`, subtle stdlib gotchas, and the hardest concurrency primitives in Go.

Think **Tour of Go + Rustlings**, verified one exercise at a time with `go test -race` and an interactive CLI runner.

## Quick Start

```bash
# 1. See all 28 exercises and your current progress
go run ./cmd/gauntlet list

# 2. Run the next unsolved exercise (with -race on concurrency/gotchas)
go run ./cmd/gauntlet next

# 3. Auto-run tests on save while editing
go run ./cmd/gauntlet watch

# 4. Verify a specific exercise by ID, slug, or keyword
go run ./cmd/gauntlet verify 1
go run ./cmd/gauntlet verify singleflight

# 5. Get progressive hints without spoiling the solution
go run ./cmd/gauntlet hint 21 1
go run ./cmd/gauntlet hint 21

# 6. Run the entire suite with the Go race detector
go run ./cmd/gauntlet all
```

You can also use `make list`, `make next`, `make watch`, `make all`, or run standard Go tests directly:

```bash
go test -race -v ./exercises/05_concurrency_boss/21_singleflight
```

## Curriculum (28 Exercises)

### Track 1: Basics & Syntax Refresher (`01_basics`)
1. **Variables, Zero Values & Iota** — `var` vs `:=`, zero values, multi-return swap, `1 << iota` bitmasks
2. **Control Flow, Switch & Range-Over-Int** — `if`-init, expressionless `switch`, Go 1.22+ `for i := range n` & per-iteration loop scoping
3. **Arrays vs Slices & Full Slice Expressions** — `[N]T` value semantics, `make`, `append`, `s[low:high:high]`, `slices.Clone`
4. **Maps, Comma-Ok & UTF-8 Runes** — nil map trap, `v, ok := m[k]`, deterministic sorted iteration, `[]rune` vs byte length
5. **Closures, Variadics & Defer Semantics** — stateful closures, `xs...`, LIFO `defer`, named-return mutation on exit

### Track 2: Types, Interfaces, Errors & Generics (`02_types_and_methods`)
6. **Structs, Pointer Receivers & Embedding** — value vs pointer receivers, nil-safe pointer methods, embedding & shadowing
7. **Interfaces, Type Switches & Typed-Nil Trap** — implicit interfaces, type switches, and returning untyped `nil` vs typed-nil pointers
8. **Error Wrapping, Joining & Panic Boundaries** — `%w`, `errors.Is`, `errors.As`, `errors.Join`, and `recover()` boundaries
9. **Generics, Constraints & Go 1.23+ Iterators** — `~T` underlying constraints, `comparable`, `iter.Seq`, `iter.Seq2`

### Track 3: Concurrency Core (`03_concurrency_core`)
10. **Goroutines, WaitGroups & Race-Free Fan-Out** — `sync.WaitGroup.Go`, bounded concurrency, disjoint slice writes
11. **Channels & Multi-Stage Pipelines** — directional channels, sender-closes discipline, leak-free `ctx.Done()` teardown
12. **Select Multiplexing & Nil-Channel Disabling** — merging channels without busy-spinning by setting closed channels to `nil`
13. **Context Deadlines, Causes & First-Success Racing** — `context.WithCancelCause`, buffered racer channels, zero-leak loser cancellation
14. **Mutexes, Once & Lock-Free Atomics** — avoiding non-reentrant mutex deadlocks, `sync.Once`, `atomic.Int64` CAS loops

### Track 4: Classic & Subtle Go Gotchas (`04_gotchas`)
15. **Slice Aliasing & Backing-Array Memory Leaks** — parent corruption + retaining 1 MiB arrays & pointer elements (verified via `weak.Pointer` + `runtime.GC()`)
16. **Defer-in-Loop Leaks & Argument Evaluation** — fixing FD/lock leaks in loops and capture-at-defer vs capture-at-return bugs
17. **JSON Numbers, `omitzero` & Time Monotonic Clocks** — `UseNumber()` for 64-bit ints, Go 1.24 `omitzero`, `time.Time.Equal` vs `==`
18. **Copy-by-Value Sync Bugs & Cond Spurious Wakeups** — pointer receivers for mutex structs and `sync.Cond` `for !cond()` loops
19. **HTTP Client Reuse, Timeouts & `io.Reader` EOF** — draining `resp.Body` for TCP keep-alive reuse and handling `(n > 0, io.EOF)`

### Track 5: Boss Concurrency Gauntlet (`05_concurrency_boss`)
20. **Bounded Worker Pool with Graceful Drain** — backpressure, `Submit(ctx)` vs `Shutdown(ctx)` without send-on-closed-channel races
21. **Generic Singleflight** — request coalescing, ref-counted partial waiter cancellation, panic recovery, `Forget(key)`
22. **Drift-Free Token Bucket Rate Limiter** — fractional refill, negative reservations, refunding cancelled `WaitN` tokens, virtual `Clock`
23. **Non-Blocking Pub/Sub with Slow-Consumer Policies** — `DropNewest` & `DropOldest` fan-out, panic-free `Unsubscribe` under contention
24. **Concurrent LRU + TTL Cache** — O(1) list+map eviction, expired-first purge, virtual clock
25. **Reusable Cyclic Barrier** — multi-generation isolation, `onTrip` action, broken-barrier cancellation & clean reset
26. **FIFO-Fair Weighted Semaphore** — preventing heavy-waiter starvation, waking blocked peers when head waiter cancels
27. **Actor Mailbox & Restarting Supervisor** — sequential actor loop, panic recovery, sliding `MaxRestarts`/`Within` window, graceful drain
28. **Concurrent DAG Task Scheduler** — Kahn's cycle detection, dynamic in-degree ready queue, `maxConcurrency` bound, fail-fast peer cancellation

## Reference Solutions Branch

On `main`, every `exercises/.../exercise.go` file starts with compiling `TODO` stubs so you have to write the implementation yourself.
If you get truly stuck or want to compare your solution with an idiomatic reference implementation:

```bash
git show solutions:exercises/05_concurrency_boss/21_singleflight/exercise.go
```
