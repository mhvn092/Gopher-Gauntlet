# gopher-gauntlet

> A progressive, test-verified Go training arena — from `var`, pointers, slices, and maps through intermediate stdlib/generics/reflection to the hardest Go gotchas and concurrency challenges.

Think **Tour of Go + Rustlings**, verified one exercise at a time with `go test -race` and an interactive CLI runner. Every `exercise.go` on `main` starts as **comment-guided `TODO` stubs** so you write every implementation yourself.

## Quick Start

```bash
# 1. See all 38 exercises and your current progress
go run ./cmd/gauntlet list

# 2. Run the next unsolved exercise (with -race on concurrency/gotchas)
go run ./cmd/gauntlet next

# 3. Auto-run tests on save while editing
go run ./cmd/gauntlet watch

# 4. Verify a specific exercise by ID, slug, or keyword
go run ./cmd/gauntlet verify 1
go run ./cmd/gauntlet verify singleflight

# 5. Get progressive hints without spoiling the solution
go run ./cmd/gauntlet hint 30 1
go run ./cmd/gauntlet hint 30

# 6. Run the entire suite with the Go race detector
go run ./cmd/gauntlet all
```

You can also use `make list`, `make next`, `make watch`, `make all`, or run standard Go tests directly:

```bash
go test -race -v ./exercises/06_concurrency_boss/30_singleflight
```

## Curriculum (38 Exercises across 6 Tracks)

### Track 1: Basics & Syntax Refresher (`01_basics`)
1. **Variables, Zero Values, Conversions & Iota** — `var` vs `:=`, zero values, explicit numeric conversions, `1 << iota` bitmasks
2. **Control Flow, Switch, Labels & Range-Over-Int** — `if`-init, expressionless `switch`, labeled breaks, Go 1.22+ `for i := range n`
3. **Pointers & Fixed-Size Value Arrays** — `&`, `*`, nil pointer guards, `[N]T` value semantics vs `*[N]T`
4. **Slices, Capacity, Full Slice Expr & `slices` Pkg** — `s[:n:n]`, `slices.Clone`, `slices.SortFunc`, `slices.Compact`, `slices.Insert`
5. **UTF-8 Strings, Runes, Bytes & Builder** — byte length vs `utf8.RuneCountInString`, `[]rune`, `strings.Cut`, `strings.Builder`
6. **Maps Deep Dive: Sets, Nested Maps & Keys** — nil map trap, comma-ok, `map[K]struct{}` sets, nested maps, deterministic sorted iteration
7. **Closures, Higher-Order Functions, Variadics & Defer** — stateful closures, `Compose`, `xs...`, LIFO `defer`, named-return error wrapping

### Track 2: Intermediate Go & Stdlib (`02_intermediate`)
8. **Structs, Receivers, Method Values & Embedding** — value vs pointer receivers, nil-safe pointer methods, method values (`acct.Deposit`), embedding & shadowing
9. **Interfaces, Composition & Type Switches** — implicit interfaces, composed `ReadResetter`, safe type assertions, type switches, `fmt.Stringer`
10. **Error Wrapping, Multi-Errors & Panic Boundaries** — `%w`, `errors.Is`, `errors.As`, `errors.Join`, `recover()` boundaries
11. **Generics: Constraints, `Stack[T]`, `Set[T]` & `Result`** — `~T` underlying constraints, `cmp.Ordered`, `Stack[T]` pointer zeroing, `Set[T]`
12. **Advanced Generics & Go 1.23+ `iter.Seq` / `iter.Pull`** — `RingBuffer[T]`, `OrderedMap[K,V]`, `iter.Seq2`, lock-step `iter.Pull` zipping
13. **`io.Reader`/`Writer`, `bufio.Scanner` & `io/fs` Traversal** — `LimitReader`, `TeeReader`, custom `bufio.SplitFunc`, `fs.WalkDir`
14. **Custom JSON, Regexp Extraction & Time Parsing** — custom `MarshalJSON`/`UnmarshalJSON`, `json.RawMessage` envelopes, `regexp`, `time.RFC3339`

### Track 3: Advanced Go & Design Patterns (`03_advanced_go`)
15. **Reflection & Struct Tag Validation/Binding** — `reflect.TypeOf`/`ValueOf`, `env` tag binding, `validate:"required"`
16. **Resilient Streaming Tested with `testing/iotest`** — surviving `OneByteReader`, `HalfReader`, and `DataErrReader` via `io.ReadFull`
17. **Functional Options, HTTP Middleware & Context Keys** — `Option func(*ServerConfig) error`, unexported `struct{}` ctx keys, `Chain` ordering
18. **`sync.Pool` Buffer Reuse & Oversized-Buffer Guard** — `Reset()`, avoiding `buf.Bytes()` aliasing, `maxKeepCap` guard

### Track 4: Concurrency Core (`04_concurrency_core`)
19. **Goroutines, WaitGroups & Race-Free Fan-Out** — `sync.WaitGroup.Go`, bounded semaphore, disjoint slice writes
20. **Channels & Leak-Free Multi-Stage Pipelines** — directional channels, sender-closes discipline, `ctx.Done()` teardown
21. **Select Multiplexing & Nil-Channel Disabling** — merging channels without busy-spinning by setting closed channels to `nil`
22. **Context Deadlines, Causes & First-Success Racing** — `context.WithCancelCause`, buffered racer channels, zero-leak loser cancellation
23. **Mutexes, `RWMutex`, `sync.Once` & Lock-Free Atomics** — non-reentrant mutex discipline, `sync.Once`, `atomic.Int64` CAS loops

### Track 5: Classic & Subtle Go Gotchas (`05_gotchas`)
24. **Typed-Nil Interfaces, Method Sets & Interface Panics** — typed-nil `error` trap, uncomparable `any == any` panic (`SafeEqual`)
25. **Slice Aliasing, Backing-Array & Pointer-Tail Leaks** — parent corruption, 1 MiB backing array retention, zeroing `[]*T` tail (verified via `weak.Pointer` + `runtime.GC()`)
26. **Defer-in-Loop Leaks, Eager Arg Eval & Named Returns** — per-iteration resource scoping, capture-at-return closures
27. **JSON Numbers/`omitzero`, Time Equality & `sync.Cond` Loops** — `UseNumber()`, Go 1.24 `omitzero`, `time.Time.Equal`, `for !cond()` loops
28. **HTTP Keep-Alive Drain, Timeouts & `io.Reader` EOF Trap** — handling `(n>0, io.EOF)`, draining `resp.Body` for TCP reuse, timeouts

### Track 6: Boss Concurrency Gauntlet (`06_concurrency_boss`)
29. **Bounded Worker Pool with Graceful Drain** — backpressure `Submit(ctx)` vs `Shutdown(ctx)` without closed-channel races
30. **Generic Singleflight** — request coalescing, ref-counted partial waiter cancellation, `*PanicError` recovery, `Forget`
31. **Drift-Free Token Bucket Rate Limiter** — fractional refill, negative reservations, cancel refunds, virtual `Clock`
32. **Non-Blocking Pub/Sub with Slow-Consumer Policies** — `DropNewest` & `DropOldest` fan-out, panic-free `Unsubscribe` & `Close`
33. **Concurrent LRU + TTL Cache** — O(1) list+map eviction, expired-first purge, virtual clock
34. **Reusable Cyclic Barrier** — multi-generation isolation, `onTrip`, broken-barrier cancellation & reset
35. **FIFO-Fair Weighted Semaphore** — preventing heavy-waiter starvation, waking peers on head cancel, concurrent-grant refund
36. **Actor Mailbox & Restarting Supervisor** — sequential actor loop, panic recovery, sliding `MaxRestarts`/`Within` window, graceful drain
37. **Concurrent DAG Task Scheduler** — Kahn's cycle detection, dynamic in-degree ready queue, `maxConcurrency`, fail-fast cancellation
38. **Concurrent Circuit Breaker State Machine** — Closed/Open/HalfOpen transitions, bounded half-open probe gating, virtual clock

## Reference Solutions Branch

On `main`, every `exercises/.../exercise.go` file starts with empty `TODO` stubs so you write all the code yourself.
If you ever get stuck or want to compare with a `-race`-verified reference implementation:

```bash
git show solutions:exercises/06_concurrency_boss/30_singleflight/exercise.go
```
