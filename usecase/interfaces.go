package usecase

import "awesomeProject1/storage"

var (
	ErrInsufficientChips = storage.ErrInsufficientChips
	ErrPlayerNotFound    = storage.ErrPlayerNotFound
)

type Players interface {
	Balance(playerID string) (int, error)
	Transfer(transferID, fromID, toID string, amount int) error
	Create(playerID string, amount int) error
	Init(players map[string]int) error
}
