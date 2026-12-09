package shop

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeRevenue struct {
	byMonth map[time.Month]float64
	err     error
	year    int
}

func (f *fakeRevenue) RevenueByMonth(year int) (map[time.Month]float64, error) {
	f.year = year
	return f.byMonth, f.err
}

func TestRevenueReport_PrintsAllTwelveMonths(t *testing.T) {
	store := &fakeRevenue{byMonth: map[time.Month]float64{
		time.January: 1234.5,
		time.March:   99.99,
	}}
	var buf bytes.Buffer

	if err := NewRevenueReport(store).Print(&buf, 2026); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if store.year != 2026 {
		t.Errorf("RevenueByMonth(%d), want 2026", store.year)
	}
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 12 {
		t.Fatalf("got %d lines, want 12:\n%s", len(lines), buf.String())
	}
	for i, want := range map[int]string{
		0:  "January   €   1234.50",
		1:  "February  €      0.00",
		2:  "March     €     99.99",
		11: "December  €      0.00",
	} {
		if lines[i] != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}
}

func TestRevenueReport_ReturnsStoreError(t *testing.T) {
	storeErr := errors.New("query failed")
	var buf bytes.Buffer

	err := NewRevenueReport(&fakeRevenue{err: storeErr}).Print(&buf, 2026)

	if !errors.Is(err, storeErr) {
		t.Errorf("got %v, want %v", err, storeErr)
	}
	if buf.Len() != 0 {
		t.Errorf("printed %q after an error", buf.String())
	}
}
