// Package scheduler_dag_runner executes a task DAG concurrently with cycle detection,
// dynamic ready-queue scheduling, maxConcurrency bound, and fail-fast cancellation.
package scheduler_dag_runner

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrCycleDetected = errors.New("cycle detected in task DAG")
	ErrInvalidDAG    = errors.New("invalid task DAG")
)

type Task struct {
	ID   string
	Deps []string
	Run  func(context.Context) error
}

func RunDAG(ctx context.Context, tasks []Task, maxConcurrency int) error {
	if len(tasks) == 0 {
		return nil
	}
	if maxConcurrency <= 0 {
		maxConcurrency = len(tasks)
	}
	byID := make(map[string]Task, len(tasks))
	inDeg := make(map[string]int, len(tasks))
	dependents := make(map[string][]string, len(tasks))

	for _, t := range tasks {
		if t.ID == "" || t.Run == nil {
			return fmt.Errorf("%w: empty ID or nil Run", ErrInvalidDAG)
		}
		if _, exists := byID[t.ID]; exists {
			return fmt.Errorf("%w: duplicate task %q", ErrInvalidDAG, t.ID)
		}
		byID[t.ID] = t
		inDeg[t.ID] = 0
	}
	for _, t := range tasks {
		seen := make(map[string]bool, len(t.Deps))
		for _, dep := range t.Deps {
			if dep == t.ID {
				return fmt.Errorf("%w: self-dep %q", ErrCycleDetected, t.ID)
			}
			if _, ok := byID[dep]; !ok {
				return fmt.Errorf("%w: unknown dep %q", ErrInvalidDAG, dep)
			}
			if seen[dep] {
				continue
			}
			seen[dep] = true
			inDeg[t.ID]++
			dependents[dep] = append(dependents[dep], t.ID)
		}
	}

	checkDeg := make(map[string]int, len(inDeg))
	var q []string
	for id, d := range inDeg {
		checkDeg[id] = d
		if d == 0 {
			q = append(q, id)
		}
	}
	visited := 0
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		visited++
		for _, ch := range dependents[cur] {
			checkDeg[ch]--
			if checkDeg[ch] == 0 {
				q = append(q, ch)
			}
		}
	}
	if visited != len(tasks) {
		return ErrCycleDetected
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		mu        sync.Mutex
		ready     []string
		remaining = len(tasks)
		firstErr  error
		inFlight  sync.WaitGroup
		sem       = make(chan struct{}, maxConcurrency)
		wake      = make(chan struct{}, len(tasks)+1)
	)
	for id, d := range inDeg {
		if d == 0 {
			ready = append(ready, id)
		}
	}
	wake <- struct{}{}

	for {
		mu.Lock()
		if firstErr != nil || remaining == 0 {
			mu.Unlock()
			break
		}
		batch := ready
		ready = nil
		mu.Unlock()

		for _, id := range batch {
			select {
			case <-runCtx.Done():
				mu.Lock()
				if firstErr == nil {
					firstErr = runCtx.Err()
				}
				mu.Unlock()
			case sem <- struct{}{}:
				if runCtx.Err() != nil {
					<-sem
					mu.Lock()
					if firstErr == nil {
						firstErr = runCtx.Err()
					}
					mu.Unlock()
					continue
				}
				task := byID[id]
				inFlight.Go(func() {
					defer func() { <-sem }()
					err := task.Run(runCtx)
					mu.Lock()
					if err != nil {
						if firstErr == nil {
							firstErr = err
						}
						cancel()
					} else {
						remaining--
						for _, child := range dependents[id] {
							inDeg[child]--
							if inDeg[child] == 0 {
								ready = append(ready, child)
							}
						}
					}
					mu.Unlock()
					select {
					case wake <- struct{}{}:
					default:
					}
				})
			}
		}

		mu.Lock()
		done := firstErr != nil || remaining == 0
		hasReady := len(ready) > 0
		mu.Unlock()
		if done {
			break
		}
		if hasReady {
			continue
		}
		select {
		case <-runCtx.Done():
			mu.Lock()
			if firstErr == nil {
				firstErr = runCtx.Err()
			}
			mu.Unlock()
		case <-wake:
		}
	}
	inFlight.Wait()
	return firstErr
}
