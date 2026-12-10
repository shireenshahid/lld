package memdb

import "sync"

type Order struct {
	ID    int64
	Email string
	Total float64
}

// Store keeps orders in memory.
type Store struct {
	mu     sync.Mutex
	orders []Order
}

func (s *Store) Save(email string, total float64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := int64(len(s.orders) + 1)
	s.orders = append(s.orders, Order{ID: id, Email: email, Total: total})
	return id, nil
}

func (s *Store) All() []Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Order(nil), s.orders...)
}
