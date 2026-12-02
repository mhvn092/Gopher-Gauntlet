// Package defer_in_loops_and_eval targets two classic `defer` gotchas:
//  1. `defer` inside a `for` loop does NOT run at the end of each iteration —
//     it accumulates until the surrounding FUNCTION returns, exhausting locks or FDs!
//  2. `defer fn(arg)` evaluates `arg` IMMEDIATELY when `defer` runs, whereas
//     `defer func() { fn(arg) }()` reads `arg` when the function returns.
package defer_in_loops_and_eval

import "io"

// ReadCloserFactory opens a resource for index i.
type Resource interface {
	io.Closer
	ReadAll() string
}

// ProcessAllInOrder opens each resource i in 0..count-1, reads its content,
// and MUST close resource i BEFORE opening resource i+1 (e.g., strict max-1-open-FD limit!).
// Fix the classic defer-in-a-loop bug by scoping each iteration in a helper function.
func ProcessAllInOrder(count int, openFn func(i int) (Resource, error)) ([]string, error) {
	out := make([]string, 0, count)
	for i := range count {
		val, err := func() (string, error) {
			r, err := openFn(i)
			if err != nil {
				return "", err
			}
			defer r.Close()
			return r.ReadAll(), nil
		}()
		if err != nil {
			return nil, err
		}
		out = append(out, val)
	}
	return out, nil
}

// MeasureFinalStatus runs `step` (which may mutate `status`) and MUST record
// the FINAL status string via `record(status)` using `defer` — NOT the initial
// value captured when `defer` was declared!
func MeasureFinalStatus(record func(string), step func(status *string)) {
	status := "init"
	defer func() {
		record(status)
	}()
	step(&status)
}
