package shop

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

// newTestStore returns a store whose clock is fixed at now.
func newTestStore(now time.Time) *MemoryStore {
	s := NewMemoryStore()
	s.now = func() time.Time { return now }
	return s
}

func TestMemoryStore_CreateGetMarkPaid(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	s := newTestStore(now)

	id1, _ := s.Create(Order{Email: "a@example.com", Total: 10})
	id2, _ := s.Create(Order{Email: "b@example.com", Total: 20})
	if id1 != 1 || id2 != 2 {
		t.Fatalf("ids = %d, %d; want 1, 2", id1, id2)
	}

	o, err := s.Get(id1)
	if err != nil || o.Email != "a@example.com" || o.Paid || !o.CreatedAt.Equal(now) {
		t.Fatalf("Get = %+v, %v", o, err)
	}

	if err := s.MarkPaid(id1); err != nil {
		t.Fatal(err)
	}
	if o, _ := s.Get(id1); !o.Paid {
		t.Error("order not paid after MarkPaid")
	}
}

func TestMemoryStore_NotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.Get(99); !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("Get: got %v, want ErrOrderNotFound", err)
	}
	if err := s.MarkPaid(99); !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("MarkPaid: got %v, want ErrOrderNotFound", err)
	}
	if err := s.Cancel(99); !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("Cancel: got %v, want ErrOrderNotFound", err)
	}
}

func TestMemoryStore_Cancel(t *testing.T) {
	s := NewMemoryStore()
	id, _ := s.Create(Order{Total: 10})

	if err := s.Cancel(id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(id); !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("Get after Cancel: got %v, want ErrOrderNotFound", err)
	}
}

func TestMemoryStore_ListUnpaid(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	s := newTestStore(now)
	old := now.Add(-4 * 24 * time.Hour)
	s.Create(Order{Email: "old-unpaid", CreatedAt: old})
	paidID, _ := s.Create(Order{Email: "old-paid", CreatedAt: old})
	s.MarkPaid(paidID)
	s.Create(Order{Email: "new-unpaid", CreatedAt: now.Add(-time.Hour)})
	s.Create(Order{Email: "old-unpaid-2", CreatedAt: old})

	got, err := s.ListUnpaid(3 * 24 * time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Email != "old-unpaid" || got[1].Email != "old-unpaid-2" {
		t.Errorf("ListUnpaid = %+v, want old-unpaid and old-unpaid-2 in ID order", got)
	}
}

func TestMemoryStore_RevenueByMonth(t *testing.T) {
	s := NewMemoryStore()
	add := func(total float64, created time.Time, paid bool) {
		id, _ := s.Create(Order{Total: total, CreatedAt: created})
		if paid {
			s.MarkPaid(id)
		}
	}
	add(10, time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC), true)
	add(15, time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC), true)
	add(99, time.Date(2026, 1, 21, 0, 0, 0, 0, time.UTC), false) // unpaid: excluded
	add(40, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), true)
	add(70, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), true) // other year: excluded

	got, err := s.RevenueByMonth(2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[time.January] != 25 || got[time.June] != 40 {
		t.Errorf("RevenueByMonth(2026) = %v, want January 25, June 40", got)
	}
}

func TestMemoryStore_ExportCSV(t *testing.T) {
	s := NewMemoryStore()
	created := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	id, _ := s.Create(Order{Email: "a@example.com", Total: 10.5, CreatedAt: created})
	s.MarkPaid(id)
	s.Create(Order{Email: "b,c@example.com", Total: 3, CreatedAt: created})

	var buf bytes.Buffer
	if err := s.ExportCSV(&buf); err != nil {
		t.Fatal(err)
	}

	want := "id,email,total,paid,created_at\n" +
		"1,a@example.com,10.50,true,2026-03-10T12:00:00Z\n" +
		"2,\"b,c@example.com\",3.00,false,2026-03-10T12:00:00Z\n"
	if buf.String() != want {
		t.Errorf("ExportCSV =\n%s\nwant\n%s", buf.String(), want)
	}
}
