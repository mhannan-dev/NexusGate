package auth

import (
	"context"
	"runtime"
	"time"
)

// checkLimiter bounds how many argon2id password checks run at once. Each check allocates
// argonMemoryKiB (19 MiB), so without a bound a burst of login requests can exhaust memory.
// With the default of one slot per CPU (at least two), peak hashing memory is about
// 19 MiB × slots.
type checkLimiter struct {
	slots chan struct{}
	wait  time.Duration
}

// defaultCheckWait is how long a login waits for a free slot before it is told to retry.
const defaultCheckWait = 5 * time.Second

func newCheckLimiter(slots int, wait time.Duration) *checkLimiter {
	if slots < 1 {
		slots = 1
	}
	return &checkLimiter{slots: make(chan struct{}, slots), wait: wait}
}

func defaultCheckLimiter() *checkLimiter {
	return newCheckLimiter(max(2, runtime.NumCPU()), defaultCheckWait)
}

// acquire waits for a free slot. It returns false when the wait expires or ctx ends first.
func (l *checkLimiter) acquire(ctx context.Context) bool {
	timer := time.NewTimer(l.wait)
	defer timer.Stop()
	select {
	case l.slots <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	case <-timer.C:
		return false
	}
}

func (l *checkLimiter) release() {
	<-l.slots
}
