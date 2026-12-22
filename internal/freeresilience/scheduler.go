// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package freeresilience

import (
	"context"
	"log"
	"time"
)

// DefaultSchedulerInterval is how often the background pass expires passed
// cooldowns and flushes health outcomes to SQLite. One minute bounds how
// stale the dashboard's cooldown countdown can look while costing one tiny
// indexed write per provider with traffic.
const DefaultSchedulerInterval = time.Minute

// clock is the scheduler's one source of time: Now to find the next aligned
// instant, After to wait for it. A test injects a fake to check the delays
// without sleeping.
type clock interface {
	Now() time.Time
	After(time.Duration) <-chan time.Time
}

type realClock struct{}

func (realClock) Now() time.Time                         { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

// nextDelay is the time left until the next multiple of every on the clock.
// The pass runs aligned to the interval (port of magpie's beat), so loops
// sharing an interval wake together, and a pass that ran late does not push
// the next one a whole interval out: it waits only what remains.
func nextDelay(now time.Time, every time.Duration) time.Duration {
	if every <= 0 {
		every = time.Millisecond
	}
	return now.Truncate(every).Add(every).Sub(now)
}

// runScheduler calls pass at every multiple of every, on clk, until ctx ends.
func runScheduler(ctx context.Context, every time.Duration, clk clock, pass func()) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-clk.After(nextDelay(clk.Now(), every)):
			pass()
		}
	}
}

// StartScheduler runs the recovery background pass until the context ends:
// every tick it lifts cooldowns whose reset has passed (the provider rejoins
// rotation without a restart) and persists the health outcome rings. It
// follows the same shape as db.StartFreeTierResetLoop and the other
// fire-and-forget background jobs.
func StartScheduler(ctx context.Context, tracker *Tracker, interval time.Duration) {
	if tracker == nil {
		return
	}
	if interval <= 0 {
		interval = DefaultSchedulerInterval
	}
	go func() {
		// An initial pass right away: cooldowns loaded from the previous run
		// that expired while the process was down are lifted at boot, not a
		// minute later.
		tracker.ExpireCooldowns()
		tracker.FlushHealth()
		runScheduler(ctx, interval, realClock{}, func() {
			if rejoined := tracker.ExpireCooldowns(); len(rejoined) > 0 {
				log.Printf("[freeresilience] %d provider(s) rejoined rotation: %v", len(rejoined), rejoined)
				// The recovery ride-along: the operator's configured order
				// already prefers these providers again on the next
				// request, and a fresh failure re-cools them with a
				// longer window (the attempts counter scales it). The
				// notification makes the recovery visible.
				if notifier, ok := tracker.Store().(RecoveryNotifier); ok {
					created := NotifyRecovery(ctx, notifier, rejoined, time.Now())
					log.Printf("[freeresilience] %d recovery notification(s) created", len(created))
				}
			}
			tracker.FlushHealth()
			tracker.FlushRadar()
		})
	}()
}
