package utilities

import "context"

type taskResult[T any] struct {
	value      T
	err        error
	generation uint64
}
type taskRequest[T any] struct {
	ctx        context.Context
	generation uint64
	run        func(context.Context) (T, error)
}

// latestTask has one worker and one replaceable pending request. UI callers own
// submission/polling; neither completed nor cancelled jobs touch widget state.
type latestTask[T any] struct {
	ctx                  context.Context
	cancel, activeCancel context.CancelFunc
	generation           uint64
	requests             chan taskRequest[T]
	results              chan taskResult[T]
}

func newLatestTask[T any]() *latestTask[T] {
	ctx, cancel := context.WithCancel(context.Background())
	task := &latestTask[T]{ctx: ctx, cancel: cancel, requests: make(chan taskRequest[T], 1), results: make(chan taskResult[T], 1)}
	go task.work()
	return task
}

func (t *latestTask[T]) submit(run func(context.Context) (T, error)) {
	t.generation++
	if t.activeCancel != nil {
		t.activeCancel()
	}
	ctx, cancel := context.WithCancel(t.ctx)
	t.activeCancel = cancel
	request := taskRequest[T]{ctx: ctx, generation: t.generation, run: run}
	select {
	case <-t.requests:
	default:
	}
	t.requests <- request
}

func (t *latestTask[T]) work() {
	for {
		select {
		case <-t.ctx.Done():
			return
		case request := <-t.requests:
			if request.ctx.Err() != nil {
				continue
			}
			value, err := request.run(request.ctx)
			select {
			case t.results <- taskResult[T]{value, err, request.generation}:
			case <-request.ctx.Done():
			}
		}
	}
}

func (t *latestTask[T]) poll() (T, error, bool) {
	for {
		select {
		case result := <-t.results:
			if result.generation == t.generation {
				return result.value, result.err, true
			}
		default:
			var zero T
			return zero, nil, false
		}
	}
}
