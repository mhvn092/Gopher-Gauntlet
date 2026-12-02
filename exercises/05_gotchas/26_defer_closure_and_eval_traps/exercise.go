// Package defer_closure_and_eval_traps covers:
//  1. `defer` inside a `for` loop leaks resources until the outer function returns.
//  2. `defer fn(arg)` evaluates `arg` immediately when `defer` runs, not at return.
//  3. `defer` reading/modifying named return values cleanly.
package defer_closure_and_eval_traps

import "io"

type Resource interface {
	io.Closer
	ReadAll() string
}

// ProcessAllInOrder opens each resource 0..count-1, calls ReadAll(), and MUST close
// resource i BEFORE opening resource i+1 (e.g. max 1 open FD at a time!).
func ProcessAllInOrder(count int, openFn func(i int) (Resource, error)) ([]string, error) {
	// TODO: scope each iteration's open + defer Close() inside a helper function
	return nil, nil
}

// MeasureFinalStatus initializes `status := "init"`, schedules a `defer` that calls
// `record(status)`, and then calls `step(&status)`.
// Must record the FINAL value of `status` after `step` runs, NOT "init"!
func MeasureFinalStatus(record func(string), step func(status *string)) {
	// TODO: use `defer func() { record(status) }()` so `status` is read at return time
}
