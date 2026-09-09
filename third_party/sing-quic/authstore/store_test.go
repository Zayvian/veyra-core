package authstore

import (
	"sync"
	"testing"
)

func TestRevocationAndStableIdentity(t *testing.T) {
	var s Store[string, string]
	s.Replace(map[string]Credential[string]{"uuid-a": {User: "alice", Secret: "p1"}, "uuid-b": {User: "bob", Secret: "p2"}})
	alice, _ := s.Get("uuid-a")
	bob, _ := s.Get("uuid-b")
	s.Replace(map[string]Credential[string]{"uuid-b": {User: "bob", Secret: "p2"}, "uuid-a": {User: "alice", Secret: "p1"}})
	select {
	case <-alice.Revoked:
		t.Fatal("unchanged user revoked")
	default:
	}
	s.Replace(map[string]Credential[string]{"uuid-b": {User: "bob", Secret: "p3"}})
	select {
	case <-alice.Revoked:
	default:
		t.Fatal("removed user still active")
	}
	select {
	case <-bob.Revoked:
	default:
		t.Fatal("password change left old session active")
	}
	newBob, _ := s.Get("uuid-b")
	if newBob.Secret != "p3" || newBob.User != "bob" {
		t.Fatal("mixed credential snapshot")
	}
}

func TestConcurrentAuthenticationAndReplacement(t *testing.T) {
	var s Store[int, int]
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < 1000; n++ {
				s.Replace(map[int]Credential[int]{1: {User: 1, Secret: "x"}})
				v, ok := s.Get(1)
				if ok && (v.User != 1 || v.Secret != "x") {
					t.Error("inconsistent snapshot")
				}
			}
		}()
	}
	wg.Wait()
}
