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

func MeasureFinalStatus(record func(string), step func(status *string)) {
	status := "init"
	defer func() {
		record(status)
	}()
	step(&status)
}
