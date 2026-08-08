package limiter

import (
	"sync"
	"time"
)

type SlidingWindowState struct {
	Request []time.Time
}

type SlidingWindowLimiter struct {
	Limit  int
	Window time.Duration
	Client map[string]*SlidingWindowState
	Mutex  sync.Mutex
}

func NewSlidingWindowLimiter(limit int, window time.Duration) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		Limit:  limit,
		Window: window,
		Client: make(map[string]*SlidingWindowState),
	}
}

func (sl *SlidingWindowLimiter) Allow(key string) bool {
	sl.Mutex.Lock()
	defer sl.Mutex.Unlock()

	curr := time.Now()
	state, exists := sl.Client[key]

	if !exists {
		sl.Client[key] = &SlidingWindowState{
			Request: []time.Time{curr},
		}
		return true
	}
	if exists {
		cutoff := curr.Add(-sl.Window)
		validRequest := make([]time.Time, 0, len(state.Request))
		for _, v := range state.Request {
			if v.After(cutoff) {
				validRequest = append(validRequest, v)
			}
		}
		state.Request = validRequest
		if len(state.Request) >= sl.Limit {
			return false
		} else {
			state.Request = append(state.Request, curr)
			return true
		}
	}
	return true
}
