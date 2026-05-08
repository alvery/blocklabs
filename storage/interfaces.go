package storage

import "errors"

var ErrInsufficientChips = errors.New("insufficient chips")
var ErrPlayerNotFound = errors.New("player not found")

type Players interface {
	Balance(playerID string) (int, error)
	Transfer(fromID, toID string, amount int) error
	Create(playerID string, amount int) error
}
