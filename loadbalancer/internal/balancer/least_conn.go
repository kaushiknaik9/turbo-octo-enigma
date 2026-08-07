package balancer

import "github.com/kaushiknaik9/turbo-octo-enigma/internal/backend"

type LeastConnection struct {
	backends []*backend.Backend
}

func NewLeastConnection(Backends []*backend.Backend) *LeastConnection {
	return &LeastConnection{
		backends: Backends,
	}
}

func (lc *LeastConnection) NextBackend() (*backend.Backend, bool) {
	var selected *backend.Backend

	for i := 0; i < len(lc.backends); i++ {
		if !lc.backends[i].IsAlive() {
			continue
		}

		if selected == nil {
			selected = lc.backends[i]
			continue
		}

		if lc.backends[i].Connections() < selected.Connections() {
			selected = lc.backends[i]
		}
	}
	if selected == nil {
		return nil, false
	}
	selected.IncrementConnections()
	return selected, true
}
