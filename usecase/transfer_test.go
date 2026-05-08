package usecase

import (
	"errors"
	"testing"

	"awesomeProject1/storage"
)

func newSvc(t *testing.T, seed map[string]int) *ChipService {
	t.Helper()
	svc := NewChipService(storage.NewInMemoryPlayers(), storage.NewInMemoryAuditLog())
	if err := svc.Init(seed); err != nil {
		t.Fatalf("Init: %v", err)
	}
	return svc
}

// --- Init ---

func TestInit(t *testing.T) {
	svc := newSvc(t, map[string]int{"p1": 5000, "p2": 3000})

	cases := []struct {
		id   string
		want int
	}{
		{"p1", 5000},
		{"p2", 3000},
	}
	for _, c := range cases {
		bal, err := svc.Balance(c.id)
		if err != nil || bal != c.want {
			t.Errorf("%s: got (%d, %v), want (%d, nil)", c.id, bal, err, c.want)
		}
	}
}

// --- Create ---

func TestCreate(t *testing.T) {
	svc := NewChipService(storage.NewInMemoryPlayers(), storage.NewInMemoryAuditLog())

	if err := svc.Create("p1", 7500); err != nil {
		t.Fatalf("Create: %v", err)
	}

	bal, _ := svc.Balance("p1")
	if bal != 7500 {
		t.Errorf("got %d, want 7500", bal)
	}
}

// --- Balance ---

func TestBalance_NotFound(t *testing.T) {
	svc := NewChipService(storage.NewInMemoryPlayers(), storage.NewInMemoryAuditLog())

	_, err := svc.Balance("ghost")
	if !errors.Is(err, ErrPlayerNotFound) {
		t.Errorf("got %v, want ErrPlayerNotFound", err)
	}
}

// --- Transfer ---

func TestTransfer_OK(t *testing.T) {
	svc := newSvc(t, map[string]int{"from": 10_000, "to": 10_000})

	if err := svc.Transfer("tx-1", "from", "to", 2000); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	from, _ := svc.Balance("from")
	to, _ := svc.Balance("to")

	if from != 8000 {
		t.Errorf("from: got %d, want 8000", from)
	}
	if to != 12000 {
		t.Errorf("to: got %d, want 12000", to)
	}
}

func TestTransfer_Idempotent(t *testing.T) {
	svc := newSvc(t, map[string]int{"from": 10_000, "to": 10_000})

	for range 3 {
		if err := svc.Transfer("tx-dup", "from", "to", 1000); err != nil {
			t.Fatalf("unexpected error on replay: %v", err)
		}
	}

	from, _ := svc.Balance("from")
	to, _ := svc.Balance("to")

	if from != 9000 {
		t.Errorf("from debited more than once: got %d, want 9000", from)
	}
	if to != 11000 {
		t.Errorf("to credited more than once: got %d, want 11000", to)
	}
}

func TestTransfer_DifferentIDs_NotIdempotent(t *testing.T) {
	svc := newSvc(t, map[string]int{"from": 10_000, "to": 10_000})

	svc.Transfer("tx-a", "from", "to", 1000)
	svc.Transfer("tx-b", "from", "to", 1000)

	from, _ := svc.Balance("from")
	if from != 8000 {
		t.Errorf("got %d, want 8000 (two distinct transfers should both apply)", from)
	}
}

func TestTransfer_SelfTransfer(t *testing.T) {
	svc := newSvc(t, map[string]int{"p1": 10_000})

	err := svc.Transfer("tx-1", "p1", "p1", 100)
	if !errors.Is(err, ErrSelfTransfer) {
		t.Errorf("got %v, want ErrSelfTransfer", err)
	}
}

func TestTransfer_ZeroAmount(t *testing.T) {
	svc := newSvc(t, map[string]int{"from": 10_000, "to": 10_000})

	err := svc.Transfer("tx-1", "from", "to", 0)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("got %v, want ErrInvalidAmount", err)
	}
}

func TestTransfer_NegativeAmount(t *testing.T) {
	svc := newSvc(t, map[string]int{"from": 10_000, "to": 10_000})

	err := svc.Transfer("tx-1", "from", "to", -1)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("got %v, want ErrInvalidAmount", err)
	}
}

func TestTransfer_ExceedsMax(t *testing.T) {
	svc := newSvc(t, map[string]int{"from": 10_000, "to": 10_000})

	err := svc.Transfer("tx-1", "from", "to", 5001)
	if !errors.Is(err, ErrAmountExceedsMax) {
		t.Errorf("got %v, want ErrAmountExceedsMax", err)
	}
}

func TestTransfer_MaxAllowed(t *testing.T) {
	svc := newSvc(t, map[string]int{"from": 10_000, "to": 10_000})

	if err := svc.Transfer("tx-1", "from", "to", 5000); err != nil {
		t.Errorf("transfer of exactly 5000 should succeed: %v", err)
	}
}

func TestTransfer_InsufficientChips(t *testing.T) {
	svc := newSvc(t, map[string]int{"from": 100, "to": 10_000})

	err := svc.Transfer("tx-1", "from", "to", 500)
	if !errors.Is(err, ErrInsufficientChips) {
		t.Errorf("got %v, want ErrInsufficientChips", err)
	}
}

func TestTransfer_SenderNotFound(t *testing.T) {
	svc := NewChipService(storage.NewInMemoryPlayers(), storage.NewInMemoryAuditLog())

	err := svc.Transfer("tx-1", "ghost", "b", 1000)
	if !errors.Is(err, ErrPlayerNotFound) {
		t.Errorf("got %v, want ErrPlayerNotFound", err)
	}
}

func TestTransfer_ReceiverNotFound(t *testing.T) {
	svc := newSvc(t, map[string]int{"from": 10_000})

	err := svc.Transfer("tx-1", "from", "ghost", 1000)
	if !errors.Is(err, ErrPlayerNotFound) {
		t.Errorf("got %v, want ErrPlayerNotFound", err)
	}
}
