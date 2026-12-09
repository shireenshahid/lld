package shop

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
	"sync"
	"time"
)

// MemoryStore keeps orders in memory. It is safe for concurrent use.
type MemoryStore struct {
	mu     sync.Mutex
	orders map[int64]Order
	nextID int64
	now    func() time.Time
}

var (
	_ OrderCreator  = (*MemoryStore)(nil)
	_ PaidMarker    = (*MemoryStore)(nil)
	_ UnpaidLister  = (*MemoryStore)(nil)
	_ RevenueSource = (*MemoryStore)(nil)
)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{orders: make(map[int64]Order), now: time.Now}
}

// Create stores the order and returns its new ID. CreatedAt is set to the
// current time unless the caller already filled it in.
func (s *MemoryStore) Create(o Order) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	o.ID = s.nextID
	if o.CreatedAt.IsZero() {
		o.CreatedAt = s.now()
	}
	s.orders[o.ID] = o
	return o.ID, nil
}

func (s *MemoryStore) Get(id int64) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	if !ok {
		return Order{}, fmt.Errorf("order #%d: %w", id, ErrOrderNotFound)
	}
	return o, nil
}

func (s *MemoryStore) MarkPaid(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	if !ok {
		return fmt.Errorf("order #%d: %w", id, ErrOrderNotFound)
	}
	o.Paid = true
	s.orders[id] = o
	return nil
}

// Cancel removes the order.
func (s *MemoryStore) Cancel(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.orders[id]; !ok {
		return fmt.Errorf("order #%d: %w", id, ErrOrderNotFound)
	}
	delete(s.orders, id)
	return nil
}

// ListUnpaid returns unpaid orders created more than olderThan ago, by ID.
func (s *MemoryStore) ListUnpaid(olderThan time.Duration) ([]Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cutoff := s.now().Add(-olderThan)
	var out []Order
	for _, o := range s.sorted() {
		if !o.Paid && o.CreatedAt.Before(cutoff) {
			out = append(out, o)
		}
	}
	return out, nil
}

// RevenueByMonth sums paid orders created in year, by month.
func (s *MemoryStore) RevenueByMonth(year int) (map[time.Month]float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[time.Month]float64)
	for _, o := range s.orders {
		if o.Paid && o.CreatedAt.Year() == year {
			out[o.CreatedAt.Month()] += o.Total
		}
	}
	return out, nil
}

// ExportCSV writes every order, by ID, with a header row.
func (s *MemoryStore) ExportCSV(w io.Writer) error {
	s.mu.Lock()
	orders := s.sorted()
	s.mu.Unlock()

	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"id", "email", "total", "paid", "created_at"}); err != nil {
		return err
	}
	for _, o := range orders {
		rec := []string{
			strconv.FormatInt(o.ID, 10),
			o.Email,
			strconv.FormatFloat(o.Total, 'f', 2, 64),
			strconv.FormatBool(o.Paid),
			o.CreatedAt.UTC().Format(time.RFC3339),
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// sorted returns the orders by ID. The caller must hold s.mu.
func (s *MemoryStore) sorted() []Order {
	out := make([]Order, 0, len(s.orders))
	for _, o := range s.orders {
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// snapshot returns an independent copy of the store.
func (s *MemoryStore) snapshot() *MemoryStore {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := &MemoryStore{orders: make(map[int64]Order, len(s.orders)), nextID: s.nextID, now: s.now}
	for id, o := range s.orders {
		c.orders[id] = o
	}
	return c
}
