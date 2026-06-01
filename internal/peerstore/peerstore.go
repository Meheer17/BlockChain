package peerstore

import "sync"

type Store struct {
	mu    sync.RWMutex
	peers map[string]struct{}
}

func New(initial []string) *Store {
	ps := &Store{peers: map[string]struct{}{}}
	for _, p := range initial {
		ps.peers[p] = struct{}{}
	}
	return ps
}

func (s *Store) Add(addr string) {
	if addr == "" {
		return
	}
	s.mu.Lock()
	s.peers[addr] = struct{}{}
	s.mu.Unlock()
}

func (s *Store) List() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, 0, len(s.peers))
	for p := range s.peers {
		out = append(out, p)
	}
	return out
}
