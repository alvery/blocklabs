package storage

import (
	"hash/fnv"
	"sync"
)

const (
	InitialChips = 10_000
	numShards    = 16
)

type playerShard struct {
	mu       sync.RWMutex
	balances map[string]int
}

type shardedPlayers struct {
	shards [numShards]playerShard
}

func NewInMemoryPlayers() Players {
	var s shardedPlayers
	for i := range s.shards {
		s.shards[i].balances = make(map[string]int)
	}
	return &s
}

func playerShardIdx(id string) int {
	h := fnv.New32a()
	h.Write([]byte(id))
	return int(h.Sum32()) & (numShards - 1)
}

func (s *shardedPlayers) Balance(playerID string) (int, error) {
	sh := &s.shards[playerShardIdx(playerID)]
	sh.mu.RLock()
	bal, ok := sh.balances[playerID]
	sh.mu.RUnlock()
	if !ok {
		return 0, ErrPlayerNotFound
	}
	return bal, nil
}

func (s *shardedPlayers) Create(playerID string, amount int) error {
	sh := &s.shards[playerShardIdx(playerID)]
	sh.mu.Lock()
	sh.balances[playerID] = amount
	sh.mu.Unlock()
	return nil
}

// Transfer debits fromID and credits toID atomically.
//
// Deadlock prevention: both shard locks are always acquired in ascending index
// order. Any two goroutines operating on the same pair of players therefore
// contend on the same ordered pair — they serialise without deadlocking.
// When both players fall in the same shard the lock is acquired exactly once.
func (s *shardedPlayers) Transfer(fromID, toID string, amount int) error {
	fi := playerShardIdx(fromID)
	ti := playerShardIdx(toID)

	loIdx, hiIdx := fi, ti
	if loIdx > hiIdx {
		loIdx, hiIdx = hiIdx, loIdx
	}

	s.shards[loIdx].mu.Lock()
	if loIdx != hiIdx {
		s.shards[hiIdx].mu.Lock()
	}
	defer func() {
		if loIdx != hiIdx {
			s.shards[hiIdx].mu.Unlock()
		}
		s.shards[loIdx].mu.Unlock()
	}()

	from := &s.shards[fi]
	to := &s.shards[ti]

	if _, ok := from.balances[fromID]; !ok {
		return ErrPlayerNotFound
	}
	if _, ok := to.balances[toID]; !ok {
		return ErrPlayerNotFound
	}
	if from.balances[fromID] < amount {
		return ErrInsufficientChips
	}

	from.balances[fromID] -= amount
	to.balances[toID] += amount
	return nil
}
