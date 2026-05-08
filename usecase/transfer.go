package usecase

import (
	"errors"
	"hash/fnv"
	"sync"
	"time"

	"awesomeProject1/storage"
)

const (
	maxTransferAmount = 5_000
	numIDShards       = 16
)

var (
	ErrSelfTransfer     = errors.New("self-transfers are not allowed")
	ErrAmountExceedsMax = errors.New("transfer amount exceeds maximum of 5000 chips")
	ErrInvalidAmount    = errors.New("transfer amount must be positive")
)

type idShard struct {
	mu        sync.RWMutex
	processed map[string]struct{}
}

type ChipService struct {
	store    storage.Players
	audit    storage.AuditLog
	idShards [numIDShards]idShard
}

func NewChipService(store storage.Players, audit storage.AuditLog) *ChipService {
	var svc ChipService
	svc.store = store
	svc.audit = audit
	for i := range svc.idShards {
		svc.idShards[i].processed = make(map[string]struct{})
	}
	return &svc
}

func idShardIdx(transferID string) int {
	h := fnv.New32a()
	h.Write([]byte(transferID))
	return int(h.Sum32()) & (numIDShards - 1)
}

func (s *ChipService) exists(playerID string) error {
	_, err := s.store.Balance(playerID)
	return err
}

func (s *ChipService) Create(playerID string, amount int) error {
	return s.store.Create(playerID, amount)
}

func (s *ChipService) Init(players map[string]int) error {
	for id, amount := range players {
		if err := s.store.Create(id, amount); err != nil {
			return err
		}
	}
	return nil
}

func (s *ChipService) Balance(playerID string) (int, error) {
	return s.store.Balance(playerID)
}

// Transfer executes a chip transfer exactly once per transferID (idempotent).
//
// Idempotency is enforced per-shard: only transfers hashing to the same shard
// serialise against each other. Transfers with different IDs that land on
// different shards proceed in parallel. The write lock is held while calling
// store.Transfer so that the balance mutation and the processed mark are
// atomic with respect to concurrent calls sharing the same transferID.
func (s *ChipService) Transfer(transferID, fromID, toID string, amount int) error {
	sh := &s.idShards[idShardIdx(transferID)]

	// Fast path: already processed.
	sh.mu.RLock()
	_, seen := sh.processed[transferID]
	sh.mu.RUnlock()
	if seen {
		return nil
	}

	if fromID == toID {
		return ErrSelfTransfer
	}
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > maxTransferAmount {
		return ErrAmountExceedsMax
	}

	sh.mu.Lock()
	defer sh.mu.Unlock()

	// Re-check after acquiring write lock (another goroutine may have raced us).
	if _, seen = sh.processed[transferID]; seen {
		return nil
	}

	if err := s.store.Transfer(fromID, toID, amount); err != nil {
		return err
	}
	sh.processed[transferID] = struct{}{}
	s.audit.Record(storage.TransferRecord{
		TransferID:   transferID,
		FromPlayerID: fromID,
		ToPlayerID:   toID,
		Amount:       amount,
		OccurredAt:   time.Now().UTC(),
	})
	return nil
}

func (s *ChipService) Transfers(playerID string) ([]storage.TransferRecord, error) {
	return s.audit.List(playerID)
}
