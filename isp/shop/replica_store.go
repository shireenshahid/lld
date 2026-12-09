package shop

import "time"

// ReplicaStore is a read-only copy of the orders, like a database replica
// used for reporting. It only sees changes made before the last Refresh.
type ReplicaStore struct {
	primary *MemoryStore
	snap    *MemoryStore
}

var (
	_ UnpaidLister  = (*ReplicaStore)(nil)
	_ RevenueSource = (*ReplicaStore)(nil)
)

func NewReplicaStore(primary *MemoryStore) *ReplicaStore {
	r := &ReplicaStore{primary: primary}
	r.Refresh()
	return r
}

// Refresh copies the current state of the primary.
func (r *ReplicaStore) Refresh() {
	r.snap = r.primary.snapshot()
}

func (r *ReplicaStore) Get(id int64) (Order, error) {
	return r.snap.Get(id)
}

func (r *ReplicaStore) ListUnpaid(olderThan time.Duration) ([]Order, error) {
	return r.snap.ListUnpaid(olderThan)
}

func (r *ReplicaStore) RevenueByMonth(year int) (map[time.Month]float64, error) {
	return r.snap.RevenueByMonth(year)
}
