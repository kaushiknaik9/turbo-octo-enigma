package limiter

import (
	"sync"
	"time"
)

type TokenBucketState struct {
	tokens    float64
	LastRefil time.Time
}

type TokenBucketLimiter struct {
	capacity   float64
	RefillRate float64
	Clients    map[string]*TokenBucketState
	Mutex      sync.Mutex
}

func NewTokenBucketLimiter(capacity float64, RefilRate float64) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		capacity:   capacity,
		RefillRate: RefilRate,
		Clients:    make(map[string]*TokenBucketState),
	}
}

func (Tl *TokenBucketLimiter) Allow(key string) bool {
	Tl.Mutex.Lock()
	defer Tl.Mutex.Unlock()

	curr := time.Now()

	state, exists := Tl.Clients[key]

	if !exists {
		Tl.Clients[key] = &TokenBucketState{
			tokens:    Tl.capacity - 1,
			LastRefil: curr,
		}
		return true
	}
	if exists {
		elapsed := curr.Sub(state.LastRefil).Seconds()
		newTokens := elapsed * Tl.RefillRate
		state.tokens += newTokens

		if state.tokens > Tl.capacity {
			state.tokens = Tl.capacity
		}
		if state.tokens < 1 {
			return false
		}
		state.tokens--
		state.LastRefil = curr
		return true
	}
	return false
}
