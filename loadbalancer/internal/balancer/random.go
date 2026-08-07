package balancer

import (
	"math/rand/v2"

	"github.com/kaushiknaik9/turbo-octo-enigma/internal/backend"
)

type Random struct {
	backends []*backend.Backend
}

func NewRandom(backends []*backend.Backend) *Random {
	return &Random{
		backends: backends,
	}
}

func (r *Random) NextBackend() (*backend.Backend, bool) {
	var AliveBackends []*backend.Backend
	for i := 0; i < len(r.backends); i++ {
		if r.backends[i].IsAlive() {
			AliveBackends = append(AliveBackends, r.backends[i])
		}
	}
	if len(AliveBackends) < 1 {
		return nil, false
	}
	randInd := rand.N(len(AliveBackends))

	return AliveBackends[randInd], true
}
