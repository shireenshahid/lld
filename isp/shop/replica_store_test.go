package shop

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestReplicaStoreServesReportsAndReminders(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	primary := newTestStore(now)
	paid, _ := primary.Create(Order{Email: "a@example.com", Total: 40, CreatedAt: now.AddDate(0, 0, -5)})
	primary.MarkPaid(paid)
	primary.Create(Order{Email: "b@example.com", Total: 15, CreatedAt: now.AddDate(0, 0, -5)})

	replica := NewReplicaStore(primary)

	var buf bytes.Buffer
	if err := NewRevenueReport(replica).Print(&buf, 2026); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "March     €     40.00") {
		t.Errorf("report:\n%s\nwant March 40.00", buf.String())
	}

	var sentTo []string
	send := func(email, _ string) error {
		sentTo = append(sentTo, email)
		return nil
	}
	if n, err := NewReminderJob(replica, send).Run(); err != nil || n != 1 || sentTo[0] != "b@example.com" {
		t.Errorf("Run = %d, %v, sent to %v; want 1 reminder to b@example.com", n, err, sentTo)
	}
}

func TestReplicaStoreLagsUntilRefresh(t *testing.T) {
	primary := NewMemoryStore()
	replica := NewReplicaStore(primary)

	id, _ := primary.Create(Order{Email: "a@example.com", Total: 10})
	if _, err := replica.Get(id); err == nil {
		t.Fatal("replica saw a new order before Refresh")
	}

	replica.Refresh()
	if o, err := replica.Get(id); err != nil || o.Email != "a@example.com" {
		t.Errorf("after Refresh: Get = %+v, %v", o, err)
	}
}

func TestReplicaStoreIsIndependentOfPrimary(t *testing.T) {
	primary := NewMemoryStore()
	id, _ := primary.Create(Order{Total: 10})
	replica := NewReplicaStore(primary)

	primary.MarkPaid(id)

	if o, _ := replica.Get(id); o.Paid {
		t.Error("change on the primary showed up in the replica without Refresh")
	}
}
