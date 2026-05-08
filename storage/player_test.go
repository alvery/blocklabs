package storage

import (
	"errors"
	"sync"
	"testing"
)

func newStore(t *testing.T, seed map[string]int) Players {
	t.Helper()
	s := NewInMemoryPlayers()
	for id, amount := range seed {
		if err := s.Create(id, amount); err != nil {
			t.Fatalf("seed Create(%q, %d): %v", id, amount, err)
		}
	}
	return s
}

func TestCreate(t *testing.T) {
	s := NewInMemoryPlayers()

	if err := s.Create("p1", 500); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	bal, err := s.Balance("p1")
	if err != nil {
		t.Fatalf("Balance: %v", err)
	}
	if bal != 500 {
		t.Errorf("got %d, want 500", bal)
	}
}

func TestCreate_Overwrites(t *testing.T) {
	s := newStore(t, map[string]int{"p1": 1000})

	if err := s.Create("p1", 9999); err != nil {
		t.Fatalf("Create: %v", err)
	}

	bal, _ := s.Balance("p1")
	if bal != 9999 {
		t.Errorf("got %d, want 9999", bal)
	}
}

func TestBalance_NotFound(t *testing.T) {
	s := NewInMemoryPlayers()

	_, err := s.Balance("ghost")
	if !errors.Is(err, ErrPlayerNotFound) {
		t.Errorf("got %v, want ErrPlayerNotFound", err)
	}
}

func TestTransfer_OK(t *testing.T) {
	s := newStore(t, map[string]int{"from": 10_000, "to": 10_000})

	if err := s.Transfer("from", "to", 2000); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	from, _ := s.Balance("from")
	to, _ := s.Balance("to")

	if from != 8000 {
		t.Errorf("from: got %d, want 8000", from)
	}
	if to != 12000 {
		t.Errorf("to: got %d, want 12000", to)
	}
}

func TestTransfer_InsufficientChips(t *testing.T) {
	s := newStore(t, map[string]int{"from": 100, "to": 10_000})

	err := s.Transfer("from", "to", 500)
	if !errors.Is(err, ErrInsufficientChips) {
		t.Errorf("got %v, want ErrInsufficientChips", err)
	}
}

func TestTransfer_SenderNotFound(t *testing.T) {
	s := newStore(t, map[string]int{"to": 10_000})

	err := s.Transfer("ghost", "to", 100)
	if !errors.Is(err, ErrPlayerNotFound) {
		t.Errorf("got %v, want ErrPlayerNotFound", err)
	}
}

func TestTransfer_ReceiverNotFound(t *testing.T) {
	s := newStore(t, map[string]int{"from": 10_000})

	err := s.Transfer("from", "ghost", 100)
	if !errors.Is(err, ErrPlayerNotFound) {
		t.Errorf("got %v, want ErrPlayerNotFound", err)
	}
}

func TestTransfer_Atomic(t *testing.T) {
	s := newStore(t, map[string]int{"from": 100, "to": 10_000})

	// transfer fails; balances must be unchanged
	s.Transfer("from", "to", 500)

	from, _ := s.Balance("from")
	to, _ := s.Balance("to")

	if from != 100 {
		t.Errorf("from mutated: got %d, want 100", from)
	}
	if to != 10_000 {
		t.Errorf("to mutated: got %d, want 10000", to)
	}
}

func TestTransfer_Concurrent(t *testing.T) {
	s := newStore(t, map[string]int{"a": 10_000, "b": 10_000})

	var wg sync.WaitGroup
	for range 100 {
		wg.Add(2)
		go func() { defer wg.Done(); s.Transfer("a", "b", 10) }()
		go func() { defer wg.Done(); s.Transfer("b", "a", 10) }()
	}
	wg.Wait()

	a, _ := s.Balance("a")
	b, _ := s.Balance("b")
	if a+b != 20_000 {
		t.Errorf("chips created or destroyed: a=%d b=%d total=%d", a, b, a+b)
	}
}
