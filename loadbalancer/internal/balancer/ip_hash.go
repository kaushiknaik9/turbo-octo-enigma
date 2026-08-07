package balancer

import (
	"hash/fnv"

	"github.com/kaushiknaik9/turbo-octo-enigma/internal/backend"
)

type IPHash struct {
	backends []*backend.Backend
}

func NewIPHash(backends []*backend.Backend) *IPHash {
	return &IPHash{
		backends: backends,
	}
}

func hash(ip string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(ip))
	return h.Sum32()
}

func (ip *IPHash) NextBackend(clientIP string) (*backend.Backend, bool) {
	hashIP := hash(clientIP)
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
