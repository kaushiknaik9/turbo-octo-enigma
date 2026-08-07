package balancer

import "github.com/kaushiknaik9/turbo-octo-enigma/internal/backend"

type RoundRobin struct {
	Backends []*backend.Backend
	current  int
}

func NewRoundRobin(backends []*backend.Backend) *RoundRobin {
	return &RoundRobin{
		Backends: backends,
		current:  0,
	}
}

func (rr *RoundRobin) NextBackend() (*backend.Backend, bool) {

	for i := 0; i < len(rr.Backends); i++ {
		selected := rr.Backends[rr.current]

		rr.current = (rr.current + 1) % len(rr.Backends)

		if selected.IsAlive() {
			return selected, true
		}
	}
	return nil, false
}
