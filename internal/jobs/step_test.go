package jobs

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestDispatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		now := time.Now()
		a, b := event{userID: 1, generation: 1, due: now.Add(time.Hour)}, event{userID: 2, generation: 1, due: now.Add(time.Millisecond)}
		ready, completed := make(chan event), make(chan event)
		go deadlines{a, b}.dispatch(ctx, ready, completed)
		check := func(want event) {
			t.Helper()
			if got := <-ready; got != want || !time.Now().Equal(want.due) {
				t.Fatalf("got %v at %v, want %v", got, time.Now(), want)
			}
		}
		check(b)
		synctest.Wait()
		b.generation++
		b.due = now.Add(2 * time.Millisecond)
		completed <- b
		check(b)
		time.Sleep(time.Until(a.due))
		// A saturated pool must still be able to return a successor.
		b.generation++
		b.due = a.due.Add(time.Second)
		completed <- b
		check(a)
		check(b)
		cancel()
		if _, ok := <-ready; ok {
			t.Fatal("unexpected dispatch after shutdown")
		}
	})
}

func overduePopulation() deadlines {
	q := make(deadlines, 100_000)
	now := time.Now().Add(-time.Hour)
	for i := range q {
		q[i] = event{userID: int64(i + 1), generation: 1, due: now.Add(time.Duration(len(q)-i) * time.Nanosecond)}
	}
	return q
}

func TestDispatch100K(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	q := overduePopulation()
	ready := make(chan event)
	go q.dispatch(ctx, ready, nil)
	for want := len(q); want > 0; want-- {
		if got := <-ready; got.userID != int64(want) {
			t.Fatalf("got visitor %d, want %d", got.userID, want)
		}
	}
	cancel()
	if _, ok := <-ready; ok {
		t.Fatal("duplicate dispatch")
	}
}

func BenchmarkDispatch100K(b *testing.B) {
	ctx, cancel := context.WithCancel(b.Context())
	q := overduePopulation()
	ready, completed := make(chan event), make(chan event)
	go q.dispatch(ctx, ready, completed)
	for b.Loop() {
		e := <-ready
		e.generation++
		e.due = e.due.Add(time.Millisecond)
		completed <- e
	}
	cancel()
	for range ready {
	}
}
