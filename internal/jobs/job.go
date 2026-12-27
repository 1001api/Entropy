package jobs

import (
	"container/heap"
	"context"
	"entropy/internal/simulation"
	"time"
)

// Only the next event owns the session. Drop it on leave or failed commit.
type session struct {
	user simulation.User
	id   int64
}

type event struct {
	userID, generation int64
	due                time.Time
	live               *session
}

type deadlines []event

func (q deadlines) Len() int           { return len(q) }
func (q deadlines) Less(i, j int) bool { return q[i].due.Before(q[j].due) }
func (q deadlines) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *deadlines) Push(x any)        { *q = append(*q, x.(event)) }
func (q *deadlines) Pop() any {
	n := len(*q) - 1
	last := (*q)[n]
	(*q)[n] = event{}
	*q = (*q)[:n]
	return last
}

// Only the dispatcher touches the heap. Keep taking completions even when all workers are busy.
func (q deadlines) dispatch(ctx context.Context, ready chan<- event, completed <-chan event) {
	defer close(ready)
	heap.Init(&q)
	timer := time.NewTimer(0)
	defer timer.Stop()
	for ctx.Err() == nil {
		var wake <-chan time.Time
		var send chan<- event
		var next event
		if len(q) > 0 {
			next = q[0]
			if wait := time.Until(next.due); wait > 0 {
				timer.Reset(wait)
				wake = timer.C
			} else {
				send = ready
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-wake:
		case send <- next:
			heap.Pop(&q)
		case e := <-completed:
			heap.Push(&q, e)
		}
	}
}
