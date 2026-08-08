package limiter

import (
	"sync"
	"time"
)

type FixedWindowState struct {
	Count       int
	WindowStart time.Time
}

type FixedWindowLimiter struct {
	Limit  int
	Window time.Duration
	Client map[string]*FixedWindowState
	Mutex  sync.Mutex //to protect the Data because of concurrent operations
}

func NewFixedWindowLimiter(limit int, window time.Duration) *FixedWindowLimiter {
	return &FixedWindowLimiter{
		Limit:  limit,
		Window: window,
		Client: make(map[string]*FixedWindowState),
	}
}

func (fl *FixedWindowLimiter) Allow(key string) bool {

	fl.Mutex.Lock()
	defer fl.Mutex.Unlock()
	curr := time.Now()
	state, exists := fl.Client[key]

	if !exists {
		fl.Client[key] = &FixedWindowState{
			Count:       1,
			WindowStart: curr,
		}
		return true
	}

	if curr.Sub(fl.Client[key].WindowStart) >= fl.Window {
		state.Count = 1
		state.WindowStart = curr
		return true
	}

	if state.Count >= fl.Limit {
		return false
	}

	state.Count++
	return true
}
