package balancer

import (
	"sort"

	"github.com/kaushiknaik9/turbo-octo-enigma/internal/backend"
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/hash"
)

type ConsistentHash struct {
	backends     []*backend.Backend
	ring         map[uint32]*backend.Backend
	sortedHashes []uint32
}

func NewConsistentHash(backends []*backend.Backend) *ConsistentHash {
	ch := &ConsistentHash{
		backends:     backends,
		ring:         make(map[uint32]*backend.Backend),
		sortedHashes: []uint32{},
	}
	for _, backend := range backends {
		h := hash.Hash(backend.URL.String())
		ch.ring[h] = backend
		ch.sortedHashes = append(ch.sortedHashes, h)
	}
	sort.Slice(ch.sortedHashes, func(i, j int) bool {
		return ch.sortedHashes[i] < ch.sortedHashes[j]
	})
	return ch
}

func (ch ConsistentHash) NextBackend(clientIP string) (*backend.Backend, bool) {
	clientHash := hash.Hash(clientIP)
	index := sort.Search(len(ch.sortedHashes), func(i int) bool {
		return ch.sortedHashes[i] >= clientHash
	})

	for i := 0; i < len(ch.sortedHashes); i++ {
		current := (index + 1) % len(ch.sortedHashes)
		selected := ch.ring[ch.sortedHashes[current]]
		if selected.IsAlive() {
			return selected, true
		}
	}
	return nil, false
}
