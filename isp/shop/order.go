package shop

import (
	"errors"
	"time"
)

var ErrOrderNotFound = errors.New("order not found")

type Order struct {
	ID        int64
	Email     string
	Total     float64
	Paid      bool
	CreatedAt time.Time
}
