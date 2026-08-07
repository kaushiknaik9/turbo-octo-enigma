package balancer

import (
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/backend"
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/hash"
)

type IPHash struct {
	backends []*backend.Backend
}

func NewIPHash(backends []*backend.Backend) *IPHash {
	return &IPHash{
		backends: backends,
	}
}

func (ip *IPHash) NextBackend(clientIP string) (*backend.Backend, bool) {
	hashIP := hash.Hash(clientIP)
	index := int(hashIP) % len(ip.backends)

	selected := ip.backends[index]
	if selected.IsAlive() {
		return selected, true
	} else {
		for i := 0; i < len(ip.backends); i++ {
			current := (index + i) % len(ip.backends)
			selected := ip.backends[current]
			if selected.IsAlive() {
				return selected, true
			}
		}
	}
	return nil, false
}
