// 9RouterX — source port and modifications by https://github.com/yanstd888/
package freeresilience

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeClock is the scheduler's clock under test control: Now is whatever the
// test has advanced it to, and After hands back the timer the test fires.
type fakeClock struct {
	mu    sync.Mutex
	now   time.Time
	due   time.Time
	waits chan time.Duration
	timer chan time.Time
}

func newFakeClock(now time.Time) *fakeClock {
	return &fakeClock{now: now, waits: make(chan time.Duration, 8)}
}

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) After(d time.Duration) <-chan time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.waits <- d
	f.due = f.now.Add(d)
	f.timer = make(chan time.Time, 1)
	return f.timer
}

// add moves the clock without firing the pending timer.
func (f *fakeClock) add(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// fire moves the clock to the timer's due time and wakes the scheduler.
func (f *fakeClock) fire() {
	f.mu.Lock()
	f.now = f.due
	now, timer := f.now, f.timer
	f.mu.Unlock()
	timer <- now
}

func TestSchedulerWaitsForRemainingTime(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 20, 0, time.UTC)
	fc := newFakeClock(start)
	var passes atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go runScheduler(ctx, time.Minute, fc, func() {
		passes.Add(1)
		fc.add(5 * time.Second) // this pass took 5s
	})

	// 20s into the minute: 40s are left, not a whole tick.
	if d := <-fc.waits; d != 40*time.Second {
		t.Fatalf("first wait = %v, want 40s", d)
	}
	fc.fire()
	// The pass ended at 12:01:05, so the next wake at 12:02:00 is 55s away:
	// a fixed tick would have waited a full minute.
	if d := <-fc.waits; d != 55*time.Second {
		t.Fatalf("second wait = %v, want 55s", d)
	}
	if n := passes.Load(); n != 1 {
		t.Fatalf("passes after fire = %d, want 1", n)
	}
}

func TestSchedulerStopsWithContext(t *testing.T) {
	fc := newFakeClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		runScheduler(ctx, time.Minute, fc, func() {})
		close(done)
	}()
	<-fc.waits
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("runScheduler did not stop with its context")
	}
}
