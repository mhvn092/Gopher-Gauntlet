package curriculum

import (
	"fmt"
	"strconv"
	"strings"
)

// Exercise describes one training unit in the Gopher Gauntlet.
type Exercise struct {
	ID         int
	Track      string
	TrackTitle string
	Slug       string
	Title      string
	Summary    string
	Race       bool
	Hints      []string
}

// PackagePath returns the Go import/test package pattern relative to module root.
func (e Exercise) PackagePath() string {
	return "./exercises/" + e.Track + "/" + e.Slug
}

// ExerciseFile returns the relative path to the editable exercise source file.
func (e Exercise) ExerciseFile() string {
	return "exercises/" + e.Track + "/" + e.Slug + "/exercise.go"
}

// TestFile returns the relative path to the test file.
func (e Exercise) TestFile() string {
	return "exercises/" + e.Track + "/" + e.Slug + "/exercise_test.go"
}

// Find locates an exercise by numeric ID (e.g. "1", "01", "21"), slug, or substring match.
func Find(query string) (Exercise, bool) {
	q := strings.TrimSpace(query)
	if q == "" {
		return Exercise{}, false
	}
	if id, err := strconv.Atoi(q); err == nil {
		for _, ex := range All {
			if ex.ID == id {
				return ex, true
			}
		}
	}
	lower := strings.ToLower(q)
	for _, ex := range All {
		if strings.ToLower(ex.Slug) == lower {
			return ex, true
		}
	}
	for _, ex := range All {
		if strings.Contains(strings.ToLower(ex.Slug), lower) ||
			strings.Contains(strings.ToLower(ex.Title), lower) {
			return ex, true
		}
	}
	return Exercise{}, false
}

// TrackLabel formats a readable track header.
func TrackLabel(ex Exercise) string {
	return fmt.Sprintf("%s (%s)", ex.TrackTitle, ex.Track)
}

// All lists every exercise in recommended learning order.
var All = []Exercise{
	// Track 1: Basics & Syntax Refresher
	{
		ID:         1,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "01_variables_and_zero_values",
		Title:      "Variables, Zero Values & Iota",
		Summary:    "var vs :=, zero values, multi-return swap, and iota bitmask flags.",
		Hints: []string{
			"Zero values in Go: int=0, string=\"\", bool=false, pointer/slice/map=nil.",
			"For bitmask flags using iota, use `1 << iota` inside a `const (...)` block.",
			"Permission checks use bitwise AND: `(perms & flag) != 0`.",
		},
	},
	{
		ID:         2,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "02_control_flow_and_loops",
		Title:      "Control Flow, Switch & Range-Over-Int",
		Summary:    "if-init statements, expressionless switch, FizzBuzz, and Go 1.22+ for range N.",
		Hints: []string{
			"Go's `switch` does NOT fall through by default — you don't need `break`.",
			"Use `switch { case cond1: ... }` as a clean replacement for if-else chains.",
			"In Go 1.22+, `for i := range n` iterates `0..n-1` cleanly, and loop variables are scoped per iteration.",
		},
	},
	{
		ID:         3,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "03_slices_and_arrays",
		Title:      "Arrays vs Slices & Full Slice Expressions",
		Summary:    "Value-semantic arrays, slice headers (len/cap), make, append, and safe sub-slicing.",
		Hints: []string{
			"Fixed-size arrays `[N]T` are copied by value when passed to functions; slices `[]T` share a backing array.",
			"Use `slices.Clone(s)` or `make([]int, len(s))` + `copy` to isolate mutations.",
			"When returning a sub-slice that callers might append to, cap it with `s[low:high:high]` or clone it.",
		},
	},
	{
		ID:         4,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "04_maps_and_strings",
		Title:      "Maps, Comma-Ok & UTF-8 Runes",
		Summary:    "Safe map writes, comma-ok distinction, sorting map keys, and rune-safe string reversal.",
		Hints: []string{
			"Reading a nil map returns the zero value; writing to a nil map PANICS. Always initialize with `make(map[K]V)`.",
			"`len(str)` counts UTF-8 bytes, not characters. Use `[]rune(str)` or `utf8.RuneCountInString` for Unicode characters.",
			"Map iteration order is randomized in Go; collect keys into a slice and `slices.Sort(keys)` for deterministic output.",
		},
	},
	{
		ID:         5,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "05_functions_closures_defer",
		Title:      "Closures, Variadics & Defer Semantics",
		Summary:    "Stateful closures, variadic slices (`xs...`), LIFO defer, and named-return mutation.",
		Hints: []string{
			"A closure captures variables by reference — returning `func() int` can maintain private counter/accumulator state.",
			"`defer` pushes calls onto a stack (LIFO), and evaluates arguments immediately when `defer` runs, NOT at function return.",
			"A deferred anonymous function CAN read and modify named return values (great for annotating errors on exit).",
		},
	},

	// Track 2: Types, Methods, Interfaces, Errors & Generics
	{
		ID:         6,
		Track:      "02_types_and_methods",
		TrackTitle: "Track 2: Types, Interfaces, Errors & Generics",
		Slug:       "06_structs_and_embedding",
		Title:      "Structs, Pointer Receivers & Embedding",
		Summary:    "Value vs pointer receivers, nil-safe pointer methods, and struct embedding vs inheritance.",
		Hints: []string{
			"Use a pointer receiver `(b *BankAccount)` whenever a method mutates the receiver or must handle `nil` safely.",
			"Embedding promotes fields and methods, but the embedded method still receives the inner embedded type as its receiver!",
			"If both outer and embedded structs define `Describe()`, the outer method shadows the inner one (which remains reachable via `outer.Inner.Describe()`).",
		},
	},
	{
		ID:         7,
		Track:      "02_types_and_methods",
		TrackTitle: "Track 2: Types, Interfaces, Errors & Generics",
		Slug:       "07_interfaces_and_nil_gotcha",
		Title:      "Interfaces, Type Switches & Typed-Nil Trap",
		Summary:    "Implicit interface satisfaction, type assertions, and avoiding the infamous typed-nil interface bug.",
		Hints: []string{
			"An interface value is a pair `(concreteType, concreteValue)`. It is `nil` ONLY when BOTH are unset.",
			"Returning `var err *ValidationError = nil` from a function returning `error` produces a NON-NIL interface!",
			"Always return untyped `nil` explicitly (`return nil`) when there is no error.",
		},
	},
	{
		ID:         8,
		Track:      "02_types_and_methods",
		TrackTitle: "Track 2: Types, Interfaces, Errors & Generics",
		Slug:       "08_errors_and_panics",
		Title:      "Error Wrapping, Joining & Panic Boundaries",
		Summary:    "Sentinel errors, %w wrapping, errors.Is/As/Join, and safe panic-to-error recovery.",
		Hints: []string{
			"Wrap errors with `fmt.Errorf(\"context: %w\", err)` so `errors.Is` and `errors.As` can inspect the chain.",
			"`errors.Join(errs...)` combines multiple non-nil errors into one error that still works with `errors.Is`/`errors.As`.",
			"Inside `defer func() { if r := recover(); r != nil { ... } }()`, set a named `(err error)` return value; preserve `error` values with `%w`.",
		},
	},
	{
		ID:         9,
		Track:      "02_types_and_methods",
		TrackTitle: "Track 2: Types, Interfaces, Errors & Generics",
		Slug:       "09_generics_and_iterators",
		Title:      "Generics, Constraints & Go 1.23+ Iterators",
		Summary:    "Generic functions/structs, ~T constraints, comparable sets, and iter.Seq / iter.Seq2.",
		Hints: []string{
			"Use `~int64` in constraints to accept defined types like `type UserID int64`.",
			"A Go 1.23+ iterator `iter.Seq[T]` is `func(yield func(T) bool)` — stop immediately when `yield(v)` returns `false`!",
			"`iter.Seq2[K, V]` yields `(index, value)` or `(key, value)` pairs; callers can `for k, v := range seq`.",
		},
	},

	// Track 3: Concurrency Core
	{
		ID:         10,
		Track:      "03_concurrency_core",
		TrackTitle: "Track 3: Concurrency Core",
		Slug:       "10_goroutines_and_waitgroups",
		Title:      "Goroutines, WaitGroups & Race-Free Fan-Out",
		Summary:    "Launching concurrent workers, avoiding data races on shared slices, and preserving result order.",
		Race:       true,
		Hints: []string{
			"Pre-allocating `results := make([]R, len(items))` lets goroutine `i` write `results[i]` with zero mutexes and zero races.",
			"Call `wg.Add(1)` BEFORE `go func()`, or use Go 1.25's `wg.Go(func() { ... })`.",
			"Always pass `i` and `item` cleanly (or rely on Go 1.22+ loop var semantics) and verify with `go test -race`.",
		},
	},
	{
		ID:         11,
		Track:      "03_concurrency_core",
		TrackTitle: "Track 3: Concurrency Core",
		Slug:       "11_channels_and_pipelines",
		Title:      "Channels & Multi-Stage Pipelines",
		Summary:    "Directional channels, generator/filter/map stages, and leak-free cancellation.",
		Race:       true,
		Hints: []string{
			"Only the sender should `close(ch)` — never the receiver.",
			"Every pipeline stage should `select` on both `<-ctx.Done()` and channel send/receive so downstream exit never leaks upstream goroutines.",
			"Remember `defer close(out)` inside each stage goroutine.",
		},
	},
	{
		ID:         12,
		Track:      "03_concurrency_core",
		TrackTitle: "Track 3: Concurrency Core",
		Slug:       "12_select_timeouts_and_nil_channels",
		Title:      "Select Multiplexing & Nil-Channel Disabling",
		Summary:    "Fan-in merging two channels without spinning by setting exhausted channels to nil.",
		Race:       true,
		Hints: []string{
			"Receiving from or sending to a `nil` channel in a `select` blocks forever — meaning that `case` is effectively disabled!",
			"In a `for a != nil || b != nil` loop, read `v, ok := <-a`; if `!ok`, set `a = nil` instead of spinning on a closed channel.",
			"Always guard sends to `out` with `case <-ctx.Done(): return`.",
		},
	},
	{
		ID:         13,
		Track:      "03_concurrency_core",
		TrackTitle: "Track 3: Concurrency Core",
		Slug:       "13_context_cancellation",
		Title:      "Context Deadlines, Causes & First-Success Racing",
		Summary:    "Racing hedged requests with WithCancelCause and ensuring zero goroutine leaks.",
		Race:       true,
		Hints: []string{
			"Use a buffered channel (`make(chan result, len(fns))`) so slower racers can finish without blocking if nobody reads them anymore.",
			"Derive a child cancelable context with `context.WithCancelCause(ctx)` and cancel the losers once the first non-error result arrives.",
			"Wait or ensure losers exit on `<-childCtx.Done()` — check whether tests assert `runtime.NumGoroutine()` returns to baseline!",
		},
	},
	{
		ID:         14,
		Track:      "03_concurrency_core",
		TrackTitle: "Track 3: Concurrency Core",
		Slug:       "14_mutexes_and_atomics",
		Title:      "Mutexes, Once & Lock-Free Atomics",
		Summary:    "Sharded/guarded state, lazy init with sync.Once, and CAS loops with atomic.Int64/Pointer.",
		Race:       true,
		Hints: []string{
			"`sync.Mutex` is NOT reentrant — calling another method that locks the same mutex deadlocks immediately.",
			"For lock-free `UpdateMax(v int64)`, load `cur := m.Load()`, if `v <= cur` return, else `m.CompareAndSwap(cur, v)` in a loop.",
			"`sync.Once` guarantees the init function runs once and all callers wait until it finishes.",
		},
	},

	// Track 4: Classic & Subtle Go Gotchas
	{
		ID:         15,
		Track:      "04_gotchas",
		TrackTitle: "Track 4: Classic & Subtle Go Gotchas",
		Slug:       "15_slice_aliasing_and_memory_leak",
		Title:      "Slice Aliasing & Backing-Array Memory Leaks",
		Summary:    "Diagnose and fix silent parent corruption and retained multi-MB backing arrays.",
		Race:       true,
		Hints: []string{
			"Appending to `sub := big[:3]` mutates `big[3]` because `cap(sub) == cap(big)`!",
			"Returning `buf[start:end]` keeps the entire `buf` alive for GC. Copy the small window into a fresh slice.",
			"When deleting pointer elements from a slice (`s = append(s[:i], s[i+1:]...)`), zero the vacated trailing slot (`s[len(s)-1] = nil`) before shrinking!",
		},
	},
	{
		ID:         16,
		Track:      "04_gotchas",
		TrackTitle: "Track 4: Classic & Subtle Go Gotchas",
		Slug:       "16_defer_in_loops_and_eval",
		Title:      "Defer-in-Loop Leaks & Argument Evaluation",
		Summary:    "Fix resource/lock exhaustion in loops and capture-at-return vs capture-at-defer bugs.",
		Race:       true,
		Hints: []string{
			"`defer` runs when the surrounding FUNCTION returns, not when the `for` block iteration ends.",
			"Extract the loop body into a helper function (or `func() { ... }()`) so `defer` runs at the end of each iteration.",
			"`defer log(x)` captures `x` when `defer` is executed; `defer func() { log(x) }()` reads `x` when the function exits.",
		},
	},
	{
		ID:         17,
		Track:      "04_gotchas",
		TrackTitle: "Track 4: Classic & Subtle Go Gotchas",
		Slug:       "17_json_and_time_gotchas",
		Title:      "JSON Numbers, omitzero & Time Monotonic Clocks",
		Summary:    "json.Decoder UseNumber(), struct tag pitfalls (omitzero vs omitempty), and time.Time.Equal.",
		Race:       true,
		Hints: []string{
			"Decoding JSON into `any` yields `float64`, losing precision on 64-bit ints! Use `dec := json.NewDecoder(...)` + `dec.UseNumber()`.",
			"`omitempty` does NOT omit zero `struct{}` or zero `time.Time`! Go 1.24's `omitzero` omits any zero-value field (or via `IsZero() bool`).",
			"`t1 == t2` compares location pointers AND monotonic clock readings! Always use `t1.Equal(t2)` (or `.Round(0).UTC()` for map keys).",
		},
	},
	{
		ID:         18,
		Track:      "04_gotchas",
		TrackTitle: "Track 4: Classic & Subtle Go Gotchas",
		Slug:       "18_copy_by_value_and_cond",
		Title:      "Copy-by-Value Sync Bugs & Cond Spurious Wakeups",
		Summary:    "Why copying a Mutex breaks synchronization, and writing a lost-signal-proof Cond queue.",
		Race:       true,
		Hints: []string{
			"Passing a struct containing `sync.Mutex` by value copies the lock state — `go vet` catches it, and `-race` blows up.",
			"Always check a `sync.Cond` predicate inside a `for !condition()` loop, NEVER an `if`!",
			"Call `cond.Signal()` or `cond.Broadcast()` after mutating state under `cond.L.Lock()`.",
		},
	},
	{
		ID:         19,
		Track:      "04_gotchas",
		TrackTitle: "Track 4: Classic & Subtle Go Gotchas",
		Slug:       "19_http_and_io_gotchas",
		Title:      "HTTP Client Reuse, Timeouts & io.Reader EOF",
		Summary:    "Draining resp.Body for keep-alive reuse, client timeouts, and handling n>0 with io.EOF.",
		Race:       true,
		Hints: []string{
			"`io.Reader.Read` is explicitly allowed to return `n > 0` AND `err == io.EOF` on the SAME call! Process `buf[:n]` BEFORE checking `err`.",
			"To reuse HTTP/1.1 keep-alive connections, drain `io.Copy(io.Discard, resp.Body)` before `resp.Body.Close()`.",
			"Never use `http.DefaultClient` (0 timeout = hang forever). Construct `&http.Client{Timeout: d}` and pass `req.WithContext(ctx)`.",
		},
	},

	// Track 5: Hardest Concurrency Boss Challenges
	{
		ID:         20,
		Track:      "05_concurrency_boss",
		TrackTitle: "Track 5: Boss Concurrency Gauntlet",
		Slug:       "20_worker_pool_with_backpressure",
		Title:      "Bounded Worker Pool with Graceful Drain",
		Summary:    "Fixed-size worker pool, bounded queue backpressure, Submit(ctx), and Shutdown(ctx).",
		Race:       true,
		Hints: []string{
			"Keep a `jobs` channel of capacity `queueSize`. `Submit(ctx, fn)` must fail fast with `ctx.Err()` if blocked or `ErrClosed` if shutting down.",
			"Guard `Submit` vs `Shutdown` carefully so `Submit` never sends on a closed `jobs` channel (use a `mu sync.RWMutex` + `closed` flag, or a `done` channel + `sync.WaitGroup` tracking active submitters!).",
			"Track active workers with a `workersWG`; in `Shutdown(ctx)`, close `jobs`, wait for `workersWG.Wait()` in a goroutine, and select against `<-ctx.Done()`.",
		},
	},
	{
		ID:         21,
		Track:      "05_concurrency_boss",
		TrackTitle: "Track 5: Boss Concurrency Gauntlet",
		Slug:       "21_singleflight",
		Title:      "Generic Singleflight with Context & Panic Safety",
		Summary:    "Coalesce duplicate concurrent calls by key, survive waiter cancellation, and propagate panics.",
		Race:       true,
		Hints: []string{
			"Store an in-flight `call[V]` struct in `map[K]*call[V]` protected by a mutex, with `done chan struct{}` and `waiters int` (or detached work).",
			"When a single caller's `ctx` cancels, only THAT caller should return `ctx.Err()` — don't abort the shared work if other callers are still waiting (or detach work onto `context.WithoutCancel`).",
			"Recover panics inside the executing goroutine and store the panic value so all waiters either panic or receive it cleanly, and remember to delete the key from the map under the lock.",
		},
	},
	{
		ID:         22,
		Track:      "05_concurrency_boss",
		TrackTitle: "Track 5: Boss Concurrency Gauntlet",
		Slug:       "22_rate_limiter_token_bucket",
		Title:      "Drift-Free Token Bucket Rate Limiter",
		Summary:    "Thread-safe Allow, Reserve, and Wait(ctx) with pluggable virtual Clock for exact testing.",
		Race:       true,
		Hints: []string{
			"Store `tokens float64` and `last time.Time` under a `sync.Mutex`. Refill `(now.Sub(last).Seconds() * rate)` clamped to `burst` on every operation.",
			"Notice tokens can become negative when a caller `Reserve`s future capacity — subsequent callers see the exact wait duration until `tokens >= 0`!",
			"In `Wait(ctx)`, compute `waitDur := reserveLocked(...)`; if `waitDur > ctx deadline`, refund the reserved tokens before returning `ctx.Err()`!",
		},
	},
	{
		ID:         23,
		Track:      "05_concurrency_boss",
		TrackTitle: "Track 5: Boss Concurrency Gauntlet",
		Slug:       "23_pub_sub_fanout_slow_consumer",
		Title:      "Non-Blocking Pub/Sub with Slow-Consumer Policies",
		Summary:    "Topic fan-out where slow consumers never stall publishers, with DropNewest / DropOldest policies.",
		Race:       true,
		Hints: []string{
			"Never hold the broker mutex while sending to subscriber channels if a send could block, and never close a channel while another goroutine could send to it.",
			"For `DropOldest`: try non-blocking `select { case ch <- msg: default: ... }`; if full, drain one item (`select { case <-ch: default: }`) and retry in a small loop.",
			"Hold a per-subscriber `mu` or `closed` flag when publishing & unsubscribing so `Unsubscribe` never causes a `send on closed channel` panic.",
		},
	},
	{
		ID:         24,
		Track:      "05_concurrency_boss",
		TrackTitle: "Track 5: Boss Concurrency Gauntlet",
		Slug:       "24_concurrent_lru_ttl_cache",
		Title:      "Concurrent LRU + TTL Cache",
		Summary:    "O(1) Get/Set/Delete with doubly-linked list + map, TTL expiration, and virtual clock.",
		Race:       true,
		Hints: []string{
			"Use Go's `container/list` (or a tiny intrusive doubly-linked list) plus `map[K]*list.Element` under a `sync.Mutex`.",
			"On `Get`, check if `now >= entry.expiresAt`: if expired, remove it and treat as a cache miss!",
			"On `Set` for an existing key, update value + TTL and `MoveToFront`; when full, evict expired entries or the tail (`Back()`) before inserting.",
		},
	},
	{
		ID:         25,
		Track:      "05_concurrency_boss",
		TrackTitle: "Track 5: Boss Concurrency Gauntlet",
		Slug:       "25_cyclic_barrier",
		Title:      "Reusable Cyclic Barrier with Cancellation",
		Summary:    "N-party synchronization barrier across generations, trip action, and broken-barrier error propagation.",
		Race:       true,
		Hints: []string{
			"Each generation needs its own `generation` struct with a `done chan struct{}` and `broken bool` so late wakeups from generation G never mix with generation G+1!",
			"When the N-th goroutine arrives, run `onTrip` (if any), advance to a fresh generation object, and `close(gen.done)` to release all waiters simultaneously.",
			"If ANY waiter's `ctx` cancels before the barrier trips, mark the CURRENT generation `broken = true`, close `gen.done`, and reset to a fresh generation so all current waiters fail with `ErrBrokenBarrier` / `ctx.Err()`.",
		},
	},
	{
		ID:         26,
		Track:      "05_concurrency_boss",
		TrackTitle: "Track 5: Boss Concurrency Gauntlet",
		Slug:       "26_bounded_weighted_semaphore",
		Title:      "FIFO-Fair Weighted Semaphore",
		Summary:    "Acquire(ctx, n) without starving heavy waiters and with instant wakeup on cancellation.",
		Race:       true,
		Hints: []string{
			"Keep a FIFO `waiters` queue (`container/list`) of `{n int64, ready chan struct{}}`. A new `Acquire(ctx, n)` succeeds immediately ONLY if `waiters.Len() == 0 && cur+n <= max`.",
			"In `Release(n)`, subtract `n`, then walk from the FRONT of `waiters`: while the head waiter fits (`cur + head.n <= max`), pop it, add `head.n`, and `close(head.ready)`. Stop as soon as the head does NOT fit (preserving strict FIFO fairness!).",
			"CRITICAL: if a waiter's `ctx` cancels AFTER `Release` already granted its tokens (and closed `ready`), you MUST either hand the tokens back via `Release(n)` or return `nil` — never leak capacity!",
		},
	},
	{
		ID:         27,
		Track:      "05_concurrency_boss",
		TrackTitle: "Track 5: Boss Concurrency Gauntlet",
		Slug:       "27_actor_mailbox_supervisor",
		Title:      "Actor Mailbox & Restarting Supervisor",
		Summary:    "Typed actor loop, panic recovery, bounded restart window (MaxRestarts/Within), and Stop(ctx).",
		Race:       true,
		Hints: []string{
			"Separate the actor's message mailbox (`chan Msg`) from its lifecycle/supervision loop.",
			"Inside the supervision loop, invoke a `runActor()` helper that catches panics via `defer recover()`; if it panics, record the timestamp and prune timestamps older than `Within`.",
			"If restart count exceeds `MaxRestarts`, transition to permanent failure (`ErrSupervisorExhausted`) and drain/reject pending sends cleanly.",
		},
	},
	{
		ID:         28,
		Track:      "05_concurrency_boss",
		TrackTitle: "Track 5: Boss Concurrency Gauntlet",
		Slug:       "28_scheduler_dag_runner",
		Title:      "Concurrent DAG Task Scheduler",
		Summary:    "Cycle detection, max-N parallelism, dynamic in-degree scheduling, and fail-fast cancellation.",
		Race:       true,
		Hints: []string{
			"Before launching any goroutines, validate the graph: missing deps, self-deps, and cycles (Kahn's algorithm with `inDegree` map).",
			"Launch `maxConcurrency` workers (or a bounded semaphore), enqueue all tasks with `inDegree == 0` into a ready queue.",
			"Whenever task `T` completes cleanly, decrement `inDegree[child]` for every dependent; when a dependent hits `0`, push it immediately to the ready queue! On first error, cancel the shared context and wait for active tasks.",
		},
	},
}
