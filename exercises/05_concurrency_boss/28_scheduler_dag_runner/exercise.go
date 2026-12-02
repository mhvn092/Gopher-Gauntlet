// Package scheduler_dag_runner implements a concurrent DAG (Directed Acyclic Graph)
// task scheduler with:
//   - Pre-execution graph validation: duplicate IDs, unknown dependencies, self-dependencies,
//     and cycle detection (`ErrCycleDetected`) via Kahn's algorithm.
//   - Dynamic ready-queue scheduling: a task starts IMMEDIATELY when all of its dependencies
//     finish (NOT level-by-level barriers!), bounded by `maxConcurrency`.
//   - Fail-fast cancellation: on the first task error, cancel the shared child context
//     and wait for any in-flight tasks to finish before returning.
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
		seenDep := make(map[string]bool, len(t.Deps))
		for _, dep := range t.Deps {
			if dep == t.ID {
				return fmt.Errorf("%w: self-dependency on %q", ErrCycleDetected, t.ID)
			}
			if _, ok := byID[dep]; !ok {
				return fmt.Errorf("%w: task %q depends on unknown %q", ErrInvalidDAG, t.ID, dep)
			}
			if seenDep[dep] {
				continue
			}
			seenDep[dep] = true
			inDeg[t.ID]++
			dependents[dep] = append(dependents[dep], t.ID)
		}
	}

	// Kahn's topological sort check for cycles before launching goroutines.
	checkDeg := make(map[string]int, len(inDeg))
	var queue []string
	for id, d := range inDeg {
		checkDeg[id] = d
		if d == 0 {
			queue = append(queue, id)
		}
	}
	visited := 0
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		visited++
		for _, child := range dependents[cur] {
			checkDeg[child]--
			if checkDeg[child] == 0 {
				queue = append(queue, child)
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
		var batch []string
		if len(ready) > 0 {
			batch = ready
			ready = nil
		}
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
				// Re-check before starting task after waiting for semaphore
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
