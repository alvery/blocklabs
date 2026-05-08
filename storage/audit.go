package storage

import (
	"sync"
	"time"
)

type TransferRecord struct {
	TransferID   string
	FromPlayerID string
	ToPlayerID   string
	Amount       int
	OccurredAt   time.Time
}

type AuditLog interface {
	Record(r TransferRecord) error
	List(playerID string) ([]TransferRecord, error)
}

type inMemoryAuditLog struct {
	mu      sync.RWMutex
	records []TransferRecord
}

func NewInMemoryAuditLog() AuditLog {
	return &inMemoryAuditLog{}
}

func (l *inMemoryAuditLog) Record(r TransferRecord) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.records = append(l.records, r)
	return nil
}

func (l *inMemoryAuditLog) List(playerID string) ([]TransferRecord, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	var result []TransferRecord
	for _, r := range l.records {
		if r.FromPlayerID == playerID || r.ToPlayerID == playerID {
			result = append(result, r)
		}
	}
	return result, nil
}
