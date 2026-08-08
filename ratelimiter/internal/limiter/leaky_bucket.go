package limiter

import (
	"sync"
	"time"
)

type LeakyBucketState struct {
	Level    float64
	LastLeak time.Time
}

type LeakyBucketLimiter struct {
	Capacity float64
	LeakRate float64
	Clients  map[string]*LeakyBucketState
	Mutex    sync.Mutex
}

func NewLeakyBucketLimiter(capacity float64, LeakRate float64) *LeakyBucketLimiter {
	return &LeakyBucketLimiter{
		Capacity: capacity,
		LeakRate: LeakRate,
		Clients:  make(map[string]*LeakyBucketState),
	}
}

func (Ll *LeakyBucketLimiter) Allow(key string) bool {

	Ll.Mutex.Lock()
	defer Ll.Mutex.Unlock()

	curr := time.Now()

	state, exists := Ll.Clients[key]
	if !exists {
		Ll.Clients[key] = &LeakyBucketState{
			Level:    1,
			LastLeak: curr,
		}
		return true
	}

	elapsed := curr.Sub(state.LastLeak).Seconds()
	leaked := elapsed * Ll.LeakRate
	state.Level -= leaked

	if state.Level < 0 {
		state.Level = 0
	}
	state.LastLeak = curr

	if state.Level >= Ll.Capacity {
		return false
	}
	state.Level++
	return true
}
