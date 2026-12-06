package order

import (
	"errors"
	"fmt"
)

type Item struct {
	SKU   string
	Price float64
	Qty   int
}

func Validate(items []Item) error {

	if len(items) == 0 {
		return errors.New("order must contain at least one item")
	}
	for _, it := range items {
		if it.Qty <= 0 {
			return fmt.Errorf("invalid quantity for %s", it.SKU)
		}
	}
	return nil
}
