// Local skysbx extension; upstream module license applies.
package authstore

import "sync"

type Credential[U comparable] struct {
	User    U
	Secret  string
	Revoked chan struct{}
}

// Store publishes credentials as one consistent snapshot. Sessions retain a
// revocation signal so removing an account also terminates existing tunnels.
type Store[K comparable, U comparable] struct {
	mu      sync.RWMutex
	records map[K]Credential[U]
}

func (s *Store[K, U]) Get(key K) (Credential[U], bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.records[key]
	return value, ok
}

func (s *Store[K, U]) Replace(records map[K]Credential[U]) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make(map[K]Credential[U], len(records))
	for key, value := range records {
		if old, ok := s.records[key]; ok && old.User == value.User && old.Secret == value.Secret {
			next[key] = old
		} else {
			value.Revoked = make(chan struct{})
			next[key] = value
		}
	}
	for key, old := range s.records {
		if value, ok := next[key]; !ok || value.Revoked != old.Revoked {
			close(old.Revoked)
		}
	}
	s.records = next
}
