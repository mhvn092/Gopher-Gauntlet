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

// Find locates an exercise by numeric ID (e.g. "1", "21"), slug, or substring match.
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

// All lists all 38 exercises in recommended learning order.
var All = []Exercise{
	// Track 1: Basics & Syntax Refresher (01-07)
	{
		ID:         1,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "01_variables_and_zero_values",
		Title:      "Variables, Zero Values, Conversions & Iota",
		Summary:    "var vs :=, zero values, explicit numeric conversions, and iota bitmask flags.",
		Hints: []string{
			"Zero values in Go: int=0, string=\"\", bool=false, pointer/slice/map=nil.",
			"Go has NO implicit numeric conversions: use `float64(a) / float64(b)` explicitly.",
			"For bitmask flags using iota, use `1 << iota` inside `const (...)`.",
		},
	},
	{
		ID:         2,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "02_control_flow_and_loops",
		Title:      "Control Flow, Switch, Labels & Range-Over-Int",
		Summary:    "if-init statements, expressionless switch, labeled breaks, and Go 1.22+ for range N.",
		Hints: []string{
			"Go's `switch` does NOT fall through by default — no `break` needed.",
			"Use `outer: for ... { for ... { break outer } }` to break out of nested loops.",
			"In Go 1.22+, `for i := range n` iterates `0..n-1` with per-iteration variable scope.",
		},
	},
	{
		ID:         3,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "03_pointers_and_arrays",
		Title:      "Pointers & Fixed-Size Value Arrays",
		Summary:    "Address-of (&), dereference (*), nil pointer guards, and [N]T value semantics.",
		Hints: []string{
			"Passing `x int` copies the integer; passing `*int` lets the function mutate the caller's variable.",
			"Always check `if a == nil || b == nil` before dereferencing pointers.",
			"Fixed-size arrays `[N]T` are copied by value when passed or assigned (unlike slices `[]T`).",
		},
	},
	{
		ID:         4,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "04_slices_and_internals",
		Title:      "Slices, Capacity, Full Slice Expr & slices Pkg",
		Summary:    "make(len, cap), append growth, s[a:b:c], slices.Clone, slices.SortFunc, slices.Compact.",
		Hints: []string{
			"Use `s[:n:n]` (full slice expression) to clamp capacity so caller appends don't overwrite `s`.",
			"Use `slices.SortFunc` (or `cmp.Compare`) for custom struct sorting without mutating the caller's slice.",
			"`slices.Compact` removes adjacent duplicates in-place on a cloned sorted slice.",
		},
	},
	{
		ID:         5,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "05_strings_runes_and_bytes",
		Title:      "UTF-8 Strings, Runes, Bytes & Builder",
		Summary:    "Byte len vs utf8.RuneCountInString, []rune indexing, strings.Cut, and strings.Builder.",
		Hints: []string{
			"`len(s)` counts UTF-8 bytes, NOT characters; use `[]rune(s)` or `utf8.RuneCountInString(s)`.",
			"`strings.Cut(s, sep)` is cleaner than `strings.SplitN(s, sep, 2)`.",
			"`strings.Builder` builds strings efficiently in O(N) without repeated allocations.",
		},
	},
	{
		ID:         6,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "06_maps_deep_dive",
		Title:      "Maps Deep Dive: Sets, Nested Maps & Keys",
		Summary:    "make, comma-ok, nil-safe reads, map[K]struct{} sets, nested grouping, and stdlib maps pkg.",
		Hints: []string{
			"Writing to a nil map PANICS — initialize with `make(map[K]V)` before assigning.",
			"Use `map[T]struct{}` for zero-memory-overhead sets.",
			"Map iteration order is randomized; sort keys via `slices.Sorted(maps.Keys(m))` or `slices.Sort`.",
		},
	},
	{
		ID:         7,
		Track:      "01_basics",
		TrackTitle: "Track 1: Basics & Syntax Refresher",
		Slug:       "07_functions_closures_defer",
		Title:      "Closures, Higher-Order Functions, Variadics & Defer",
		Summary:    "Stateful closures, function composition, variadics (xs...), LIFO defer, named returns.",
		Hints: []string{
			"Closures capture outer variables by reference, preserving state across invocations.",
			"`defer` runs LIFO when the enclosing function returns, and can read/modify named return values.",
			"Pass a slice into a variadic function `fn(xs...)` using `...`.",
		},
	},

	// Track 2: Intermediate Go (08-14)
	{
		ID:         8,
		Track:      "02_intermediate",
		TrackTitle: "Track 2: Intermediate Go & Stdlib",
		Slug:       "08_structs_methods_and_embedding",
		Title:      "Structs, Receivers, Method Values & Embedding",
		Summary:    "Value vs pointer receivers, nil-safe pointer methods, method values, embedding & shadowing.",
		Hints: []string{
			"Pointer receivers `(b *BankAccount)` are required to mutate state or handle `nil` receivers safely.",
			"Struct embedding promotes fields and methods, while outer methods shadow inner ones.",
			"A method value like `acct.Deposit` binds the receiver and can be passed as `func(int64)`.",
		},
	},
	{
		ID:         9,
		Track:      "02_intermediate",
		TrackTitle: "Track 2: Intermediate Go & Stdlib",
		Slug:       "09_interfaces_and_composition",
		Title:      "Interfaces, Composition & Type Switches",
		Summary:    "Implicit satisfaction, composed interfaces, safe type assertions, type switches, Stringer.",
		Hints: []string{
			"Always use comma-ok `v, ok := x.(Target)` unless inside a type switch `switch x := v.(type)`.",
			"Compose small interfaces (like `ReadResetter` embedding `io.Reader`) rather than large monoliths.",
			"Implement `String() string` to satisfy `fmt.Stringer`.",
		},
	},
	{
		ID:         10,
		Track:      "02_intermediate",
		TrackTitle: "Track 2: Intermediate Go & Stdlib",
		Slug:       "10_errors_and_panics",
		Title:      "Error Wrapping, Multi-Errors & Panic Boundaries",
		Summary:    "Sentinel errors, %w wrapping, errors.Is/As/Join, custom Unwrap() []error, recover().",
		Hints: []string{
			"Wrap errors with `fmt.Errorf(\"context: %w\", err)` so `errors.Is` and `errors.As` traverse the chain.",
			"`errors.Join(errs...)` combines multiple non-nil errors into one inspectable error.",
			"Inside `defer func() { if r := recover(); r != nil { ... } }()`, assign to a named `(err error)` return.",
		},
	},
	{
		ID:         11,
		Track:      "02_intermediate",
		TrackTitle: "Track 2: Intermediate Go & Stdlib",
		Slug:       "11_generics_basics_and_constraints",
		Title:      "Generics: Constraints, Stack[T], Set[T] & Result[T]",
		Summary:    "Type parameters, ~T underlying constraints, cmp.Ordered, generic Stack, Set, and Result.",
		Hints: []string{
			"Use `~int64` in constraints to match defined types like `type UserID int64`.",
			"`cmp.Ordered` (Go 1.21+) covers ints, floats, and strings for `<`, `<=`, `>`, `>=`.",
			"Zero out popped slice elements in `Stack[T].Pop()` so pointers aren't retained.",
		},
	},
	{
		ID:         12,
		Track:      "02_intermediate",
		TrackTitle: "Track 2: Intermediate Go & Stdlib",
		Slug:       "12_generics_advanced_and_iterators",
		Title:      "Advanced Generics & Go 1.23+ iter.Seq / iter.Pull",
		Summary:    "Generic RingBuffer[T], OrderedMap[K,V], iter.Seq / iter.Seq2, and iter.Pull zipping.",
		Hints: []string{
			"An `iter.Seq[V]` is `func(yield func(V) bool)` — return immediately when `yield(v)` is false.",
			"Use `iter.Pull(seq)` (`next, stop := iter.Pull(seq); defer stop()`) to lock-step zip two `iter.Seq` streams!",
			"For `OrderedMap[K, V]`, maintain a `keys []K` slice alongside `vals map[K]V` (or a list) to preserve insertion order.",
		},
	},
	{
		ID:         13,
		Track:      "02_intermediate",
		TrackTitle: "Track 2: Intermediate Go & Stdlib",
		Slug:       "13_io_bufio_and_fs",
		Title:      "io.Reader/Writer, bufio.Scanner & io/fs Traversal",
		Summary:    "Custom io.Reader, bufio.Scanner token splitting, io.TeeReader/LimitReader, and fs.WalkDir.",
		Hints: []string{
			"Use `bufio.NewScanner(r)` with `scanner.Split(...)` (or `bufio.ScanWords` / custom SplitFunc) to stream tokens.",
			"`io.LimitReader(r, n)` caps bytes read; `io.TeeReader(r, w)` mirrors reads into `w`.",
			"Use `fs.WalkDir(fsys, \".\", func(path string, d fs.DirEntry, err error) error { ... })` to walk virtual `fs.FS` trees.",
		},
	},
	{
		ID:         14,
		Track:      "02_intermediate",
		TrackTitle: "Track 2: Intermediate Go & Stdlib",
		Slug:       "14_encoding_regex_and_time",
		Title:      "Custom JSON, Regexp Extraction & Time Parsing",
		Summary:    "Custom MarshalJSON/UnmarshalJSON, json.RawMessage polymorphic envelopes, regexp, time formatting.",
		Hints: []string{
			"Define an unexported type alias inside `MarshalJSON` / `UnmarshalJSON` to avoid infinite recursion!",
			"`json.RawMessage` delays unmarshaling a payload until you inspect the envelope `Type` field.",
			"Go's reference time layout is `Mon Jan 2 15:04:05 MST 2006` (`time.RFC3339` for ISO-8601).",
		},
	},

	// Track 3: Advanced Go & Patterns (15-18)
	{
		ID:         15,
		Track:      "03_advanced_go",
		TrackTitle: "Track 3: Advanced Go & Design Patterns",
		Slug:       "15_reflection_and_struct_tags",
		Title:      "Reflection & Struct Tag Validation/Binding",
		Summary:    "reflect.TypeOf/ValueOf, struct tags (tag.Lookup), validating required/min rules, setting fields.",
		Hints: []string{
			"Accept pointer-to-struct (`v := reflect.ValueOf(dst)`); verify `v.Kind() == reflect.Pointer && v.Elem().Kind() == reflect.Struct`.",
			"Use `fieldType.Tag.Lookup(\"env\")` and check `fieldVal.CanSet()` before calling `SetString`/`SetInt`.",
			"For validation, inspect `validate` tags on both struct values and pointers to structs.",
		},
	},
	{
		ID:         16,
		Track:      "03_advanced_go",
		TrackTitle: "Track 3: Advanced Go & Design Patterns",
		Slug:       "16_testing_iotest_and_resilience",
		Title:      "Resilient Streaming Tested with testing/iotest",
		Summary:    "Writing rock-solid io.Reader consumers that survive 1-byte reads, data+EOF, and retries.",
		Hints: []string{
			"`testing/iotest.OneByteReader` feeds 1 byte per Read call; `DataErrReader` returns `(n>0, io.EOF)` together.",
			"Read exact framing headers with `io.ReadFull(r, hdr[:])` rather than a single `r.Read`!",
			"Process `n > 0` bytes BEFORE inspecting `err`.",
		},
	},
	{
		ID:         17,
		Track:      "03_advanced_go",
		TrackTitle: "Track 3: Advanced Go & Design Patterns",
		Slug:       "17_functional_options_and_middleware",
		Title:      "Functional Options, HTTP Middleware & Context Keys",
		Summary:    "Idiomatic `Option func(*cfg) error`, http.Handler middleware chain, unexported typed ctx keys.",
		Hints: []string{
			"Define `type ctxKey struct{}` (unexported zero-size struct!) as the key in `context.WithValue` to prevent collisions.",
			"Apply middleware in reverse order (`for i := len(mws)-1; i >= 0; i--`) so the first listed middleware runs outermost!",
			"Functional options `func(*ServerConfig) error` allow clean validation and sensible defaults.",
		},
	},
	{
		ID:         18,
		Track:      "03_advanced_go",
		TrackTitle: "Track 3: Advanced Go & Design Patterns",
		Slug:       "18_sync_pool_and_zero_alloc",
		Title:      "sync.Pool Buffer Reuse & Oversized-Buffer Guard",
		Summary:    "Borrowing/resetting bytes.Buffer in sync.Pool without leaking giant buffers or aliasing data.",
		Hints: []string{
			"Always `buf.Reset()` before returning a buffer to `sync.Pool` (or right after `Get()`).",
			"NEVER return a slice backed by a pooled buffer's internal array (`buf.Bytes()`) — copy/return `buf.String()` or a cloned `[]byte`!",
			"Skip `pool.Put(buf)` if `buf.Cap() > maxKeepCap` so one giant request doesn't pin megabytes in the pool forever.",
		},
	},

	// Track 4: Concurrency Core (19-23)
	{
		ID:         19,
		Track:      "04_concurrency_core",
		TrackTitle: "Track 4: Concurrency Core",
		Slug:       "19_goroutines_and_waitgroups",
		Title:      "Goroutines, WaitGroups & Race-Free Fan-Out",
		Summary:    "sync.WaitGroup.Go, bounded worker semaphore, disjoint slice writes preserving order.",
		Race:       true,
		Hints: []string{
			"Pre-allocate `results := make([]R, len(items))` so goroutine `i` writes `results[i]` with zero mutexes.",
			"Bound concurrency with a buffered channel `sem := make(chan struct{}, maxWorkers)`.",
			"Use `wg.Go(func() { ... })` (Go 1.25+) or `wg.Add(1)` before `go func()` + `defer wg.Done()`.",
		},
	},
	{
		ID:         20,
		Track:      "04_concurrency_core",
		TrackTitle: "Track 4: Concurrency Core",
		Slug:       "20_channels_and_pipelines",
		Title:      "Channels & Leak-Free Multi-Stage Pipelines",
		Summary:    "Directional channels, sender-closes discipline, generator/filter/map stages with ctx teardown.",
		Race:       true,
		Hints: []string{
			"Only the sender calls `close(out)` (via `defer close(out)` inside the goroutine).",
			"Every send AND receive must `select` on `<-ctx.Done()` so early exit never leaks upstream goroutines.",
			"Wire stages cleanly: `Generate -> Filter -> Map`.",
		},
	},
	{
		ID:         21,
		Track:      "04_concurrency_core",
		TrackTitle: "Track 4: Concurrency Core",
		Slug:       "21_select_timeouts_and_nil_channels",
		Title:      "Select Multiplexing & Nil-Channel Disabling",
		Summary:    "Merging two channels without spinning on closed channels by setting them to nil.",
		Race:       true,
		Hints: []string{
			"Reading from a closed channel returns `(zero, false)` immediately (100% CPU spin if not handled!).",
			"Setting `a = nil` inside `for a != nil || b != nil` disables `case v, ok := <-a:` cleanly.",
			"Always guard sends to `out` with `case <-ctx.Done(): return`.",
		},
	},
	{
		ID:         22,
		Track:      "04_concurrency_core",
		TrackTitle: "Track 4: Concurrency Core",
		Slug:       "22_context_cancellation_and_racing",
		Title:      "Context Deadlines, Causes & First-Success Racing",
		Summary:    "Racing hedged requests with WithCancelCause and ensuring zero goroutine leaks.",
		Race:       true,
		Hints: []string{
			"Buffer the result channel to `len(fns)` so cancelled losers can still send and exit without blocking.",
			"Cancel losers via `context.WithCancelCause(ctx)` as soon as the first `err == nil` arrives.",
			"If every function fails, combine all errors with `errors.Join`.",
		},
	},
	{
		ID:         23,
		Track:      "04_concurrency_core",
		TrackTitle: "Track 4: Concurrency Core",
		Slug:       "23_mutexes_rwmutex_once_atomics",
		Title:      "Mutexes, RWMutex, sync.Once & Lock-Free Atomics",
		Summary:    "Avoiding non-reentrant mutex deadlocks, sync.Once, and CAS loops with atomic.Int64.",
		Race:       true,
		Hints: []string{
			"`sync.Mutex` is NOT reentrant — share internal `xxxLocked()` helpers instead of re-locking.",
			"For lock-free `Observe(v)`, loop: `cur := a.max.Load()`; if `v <= cur` return; `a.max.CompareAndSwap(cur, v)`.",
			"`sync.Once` guarantees initialization runs once and blocks concurrent readers until complete.",
		},
	},

	// Track 5: Classic & Subtle Go Gotchas (24-28)
	{
		ID:         24,
		Track:      "05_gotchas",
		TrackTitle: "Track 5: Classic & Subtle Go Gotchas",
		Slug:       "24_typed_nil_and_interface_equality",
		Title:      "Typed-Nil Interfaces, Method Sets & Interface Panics",
		Summary:    "Typed-nil `error` trap, uncomparable dynamic interface equality (`==`), pointer method sets.",
		Race:       true,
		Hints: []string{
			"An interface `(type, value)` is `nil` ONLY when both are nil — never return a typed-nil `*MyErr` as `error`!",
			"Comparing two `any` values with `==` PANICS at runtime if both hold an uncomparable type like `[]int` or `map`!",
			"Use `reflect.TypeOf(a).Comparable()` or `reflect.DeepEqual` in `SafeEqual(a, b any)`.",
		},
	},
	{
		ID:         25,
		Track:      "05_gotchas",
		TrackTitle: "Track 5: Classic & Subtle Go Gotchas",
		Slug:       "25_slice_aliasing_and_memory_leaks",
		Title:      "Slice Aliasing, Backing-Array & Pointer-Tail Leaks",
		Summary:    "Parent corruption on append, releasing 1 MiB backing arrays, zeroing deleted []*T slots.",
		Race:       true,
		Hints: []string{
			"Use full slice expression `src[:idx:idx]` so `append` allocates instead of overwriting `src[idx]`.",
			"Copy small slices out of large buffers (`make` + `copy`) so GC can free the large buffer.",
			"When deleting from `[]*T`, zero the vacated trailing slot (or use `slices.Delete`).",
		},
	},
	{
		ID:         26,
		Track:      "05_gotchas",
		TrackTitle: "Track 5: Classic & Subtle Go Gotchas",
		Slug:       "26_defer_closure_and_eval_traps",
		Title:      "Defer-in-Loop Leaks, Eager Arg Eval & Named Returns",
		Summary:    "Scoping defers per loop iteration, capturing final values in deferred closures, named-return traps.",
		Race:       true,
		Hints: []string{
			"`defer` runs when the enclosing FUNCTION returns, not at the end of a `for` iteration.",
			"Wrap each loop iteration in a helper function so `defer r.Close()` executes before the next iteration.",
			"`defer fn(x)` evaluates `x` immediately; `defer func() { fn(x) }()` evaluates `x` at function return.",
		},
	},
	{
		ID:         27,
		Track:      "05_gotchas",
		TrackTitle: "Track 5: Classic & Subtle Go Gotchas",
		Slug:       "27_json_time_and_copy_sync_traps",
		Title:      "JSON Numbers/omitzero, Time Equality & sync.Cond Loops",
		Summary:    "UseNumber() vs float64 precision loss, omitzero, time.Equal, pointer receivers, Cond for-loops.",
		Race:       true,
		Hints: []string{
			"`json.NewDecoder(r)` + `dec.UseNumber()` avoids `float64` precision loss on 64-bit integers.",
			"`omitzero` (Go 1.24+) omits zero `time.Time` and zero structs where `omitempty` does not!",
			"Use `t1.Equal(t2)` instead of `==`, pointer receivers on mutex structs, and `for !cond()` around `cond.Wait()`.",
		},
	},
	{
		ID:         28,
		Track:      "05_gotchas",
		TrackTitle: "Track 5: Classic & Subtle Go Gotchas",
		Slug:       "28_http_io_and_goroutine_leaks",
		Title:      "HTTP Keep-Alive Drain, Timeouts & io.Reader EOF Trap",
		Summary:    "Handling (n>0, io.EOF), draining resp.Body for TCP reuse, timeouts, and buffered leak-free exits.",
		Race:       true,
		Hints: []string{
			"Always process `buf[:n]` when `n > 0` BEFORE checking `err == io.EOF`.",
			"Drain `io.Copy(io.Discard, resp.Body)` before `resp.Body.Close()` so HTTP/1.1 keep-alive connections are reused.",
			"Construct `&http.Client{Timeout: ...}` and bind `ctx` with `http.NewRequestWithContext`.",
		},
	},

	// Track 6: Boss Concurrency Gauntlet (29-38)
	{
		ID:         29,
		Track:      "06_concurrency_boss",
		TrackTitle: "Track 6: Boss Concurrency Gauntlet",
		Slug:       "29_worker_pool_with_backpressure",
		Title:      "Bounded Worker Pool with Graceful Drain",
		Summary:    "Fixed-size worker pool, bounded queue backpressure, Submit(ctx), and Shutdown(ctx).",
		Race:       true,
		Hints: []string{
			"Use a `stopAccept` channel + `submitWG` under a mutex so `Shutdown` only closes `jobs` after all active `Submit`s return.",
			"In `Submit(ctx, fn)`, select on `<-stopAccept`, `<-ctx.Done()`, and `p.jobs <- fn`.",
			"In `Shutdown(ctx)`, close `stopAccept`, wait `submitWG.Wait()`, close `jobs`, then wait for `workersWG` or `ctx.Done()`.",
		},
	},
	{
		ID:         30,
		Track:      "06_concurrency_boss",
		TrackTitle: "Track 6: Boss Concurrency Gauntlet",
		Slug:       "30_singleflight",
		Title:      "Generic Singleflight with Context & Panic Safety",
		Summary:    "Coalesce duplicate concurrent calls by key, survive partial waiter cancel, recover panics.",
		Race:       true,
		Hints: []string{
			"Track an active `call[V]` per key with `done chan struct{}`, `waiters int`, and a cancellable work context.",
			"Only cancel the shared `workCtx` if `waiters` drops to `0` when callers cancel!",
			"Recover panics in the worker goroutine into `*PanicError`, delete the key from the map, and close `done`.",
		},
	},
	{
		ID:         31,
		Track:      "06_concurrency_boss",
		TrackTitle: "Track 6: Boss Concurrency Gauntlet",
		Slug:       "31_rate_limiter_token_bucket",
		Title:      "Drift-Free Token Bucket Rate Limiter",
		Summary:    "Thread-safe AllowN & WaitN(ctx) with future reservations, cancel refunds, and virtual Clock.",
		Race:       true,
		Hints: []string{
			"Refill `tokens = min(burst, tokens + elapsed*rate)` under mutex on each call.",
			"In `WaitN(ctx, n)`, reserve tokens upfront (allowing `tokens` to go negative) if wait <= ctx deadline.",
			"If `ctx.Done()` fires before `clock.After(waitDur)`, re-lock and refund `n` tokens (clamped to `burst`).",
		},
	},
	{
		ID:         32,
		Track:      "06_concurrency_boss",
		TrackTitle: "Track 6: Boss Concurrency Gauntlet",
		Slug:       "32_pub_sub_fanout_slow_consumer",
		Title:      "Non-Blocking Pub/Sub with Slow-Consumer Policies",
		Summary:    "Topic fan-out where slow consumers never stall publishers, with DropNewest / DropOldest.",
		Race:       true,
		Hints: []string{
			"Snapshot topic subscribers under `b.mu.RLock()`, release `b.mu`, then deliver to each subscriber.",
			"Protect each subscriber's `closed` flag and `ch` with a per-subscriber `mu sync.Mutex` so `Publish` never sends on a closed channel.",
			"For `DropOldest`, drain one item from `s.ch` on full and retry in a short loop.",
		},
	},
	{
		ID:         33,
		Track:      "06_concurrency_boss",
		TrackTitle: "Track 6: Boss Concurrency Gauntlet",
		Slug:       "33_concurrent_lru_ttl_cache",
		Title:      "Concurrent LRU + TTL Cache",
		Summary:    "O(1) Get/Set/Delete with doubly-linked list + map, TTL expiration, and virtual clock.",
		Race:       true,
		Hints: []string{
			"Use `container/list` + `map[K]*list.Element` guarded by `sync.Mutex`.",
			"Check `!now.Before(ent.expiresAt)` on `Get`; if expired, remove and return `(zero, false)`.",
			"On `Set` at capacity, purge expired entries before evicting the LRU tail (`ll.Back()`).",
		},
	},
	{
		ID:         34,
		Track:      "06_concurrency_boss",
		TrackTitle: "Track 6: Boss Concurrency Gauntlet",
		Slug:       "34_cyclic_barrier",
		Title:      "Reusable Cyclic Barrier with Cancellation",
		Summary:    "N-party synchronization barrier across generations, trip action, and broken-barrier reset.",
		Race:       true,
		Hints: []string{
			"Use a dedicated `*generation{done chan struct{}, broken bool}` struct per round to avoid cross-generation races.",
			"The N-th party runs `onTrip()`, swaps in a fresh generation, and closes `g.done`.",
			"On `ctx.Done()`, if still on the same unbroken generation, set `g.broken = true`, close `g.done`, and reset to a fresh generation.",
		},
	},
	{
		ID:         35,
		Track:      "06_concurrency_boss",
		TrackTitle: "Track 6: Boss Concurrency Gauntlet",
		Slug:       "35_bounded_weighted_semaphore",
		Title:      "FIFO-Fair Weighted Semaphore",
		Summary:    "Acquire(ctx, n) without starving heavy waiters, waking blocked peers on head cancel.",
		Race:       true,
		Hints: []string{
			"Only acquire immediately if `waiters.Len() == 0 && max-cur >= n`.",
			"In `Release(n)`, pop and wake consecutive head waiters while `max-cur >= head.n`; stop at the first head that doesn't fit.",
			"If a waiter's `ctx.Done()` fires: if `w.ready` was already closed concurrently, refund `n` (`cur -= n`); else remove from `waiters` AND call `notifyWaitersLocked()`!",
		},
	},
	{
		ID:         36,
		Track:      "06_concurrency_boss",
		TrackTitle: "Track 6: Boss Concurrency Gauntlet",
		Slug:       "36_actor_mailbox_supervisor",
		Title:      "Actor Mailbox & Restarting Supervisor",
		Summary:    "Typed actor loop, panic recovery, bounded sliding restart window, and Stop(ctx) drain.",
		Race:       true,
		Hints: []string{
			"Run message handling inside a helper with `defer recover()` so panics return `panicked = true` to the supervisor loop.",
			"Prune restart timestamps older than `now.Add(-policy.Within)`; if `len > policy.MaxRestarts`, enter `StateExhausted` and close mailbox cleanly.",
			"Coordinate `Send` and `Stop` using `stopAccept` + `sendWG` so `Send` never hits a closed mailbox.",
		},
	},
	{
		ID:         37,
		Track:      "06_concurrency_boss",
		TrackTitle: "Track 6: Boss Concurrency Gauntlet",
		Slug:       "37_scheduler_dag_runner",
		Title:      "Concurrent DAG Task Scheduler",
		Summary:    "Kahn's cycle detection, dynamic in-degree ready queue, maxConcurrency bound, fail-fast cancel.",
		Race:       true,
		Hints: []string{
			"Validate duplicate IDs, self-deps, missing deps, and cycles (Kahn's algorithm) before spawning any goroutines.",
			"As each task finishes, decrement `inDeg[child]` under mutex; push children reaching `0` to `ready` and notify the scheduler loop immediately.",
			"On first non-nil error, store `firstErr`, cancel `runCtx`, and wait for all active tasks before returning.",
		},
	},
	{
		ID:         38,
		Track:      "06_concurrency_boss",
		TrackTitle: "Track 6: Boss Concurrency Gauntlet",
		Slug:       "38_circuit_breaker",
		Title:      "Concurrent Circuit Breaker State Machine",
		Summary:    "Closed/Open/HalfOpen transitions, single/bounded half-open probe gating, virtual clock.",
		Race:       true,
		Hints: []string{
			"States: `StateClosed` (counts consecutive/window failures), `StateOpen` (rejects with `ErrOpen` until `openUntil`), `StateHalfOpen` (allows up to `maxHalfOpenProbes` in flight).",
			"Check `now.After(openUntil)` (or `!now.Before(openUntil)`) under mutex to transition `Open -> HalfOpen` cleanly on the first caller.",
			"In `HalfOpen`, a probe success closes the circuit after `successThreshold` successes; a probe failure immediately trips back to `Open`!",
		},
	},
}
