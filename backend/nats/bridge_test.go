package nats

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"nats-ui/config"
	"nats-ui/internal/natstest"
	"nats-ui/models"

	gonats "github.com/nats-io/nats.go"
)

const connID = "test"

// newTestBridge returns a bridge connected to a fresh server, plus a client
// for changing that server behind the bridge's back. The list cache never
// expires during a test, so it only changes when the bridge invalidates it.
func newTestBridge(t *testing.T) (*Bridge, gonats.JetStreamContext) {
	t.Helper()
	url, js := natstest.Start(t)
	b := NewBridge(&config.TimeoutConfig{
		ConnectionTimeout:   5 * time.Second,
		StreamListTimeout:   10 * time.Second,
		ConsumerListTimeout: 10 * time.Second,
		ListCacheTTL:        time.Hour,
	})
	if _, err := b.Connect(models.Connection{ID: connID, URL: url}); err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { b.Disconnect(connID) })
	return b, js
}

// refreshCache drops the cached lists and loads them again.
func refreshCache(t *testing.T, b *Bridge) {
	t.Helper()
	ac := b.connections[connID]
	ac.cache.invalidate()
	if _, err := b.getAllConsumersCached(ac); err != nil {
		t.Fatalf("warm cache: %v", err)
	}
}

func searchConsumers(t *testing.T, b *Bridge, offset, limit int, search string) ([]string, int) {
	t.Helper()
	page, err := b.GetConsumersPaginated(connID, offset, limit, search)
	if err != nil {
		t.Fatalf("search %q: %v", search, err)
	}
	got := []string{}
	for _, c := range page.Consumers {
		got = append(got, c.StreamName+"/"+c.Name)
	}
	return got, page.Total
}

func streamNames(t *testing.T, b *Bridge) []string {
	t.Helper()
	page, err := b.GetStreamsPaginated(connID, 0, 100, "")
	if err != nil {
		t.Fatalf("list streams: %v", err)
	}
	got := []string{}
	for _, s := range page.Streams {
		got = append(got, s.Name)
	}
	return got
}

func assertNames(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDeleteStreams(t *testing.T) {
	b, js := newTestBridge(t)

	// More streams than workers, so the concurrency limit is exercised.
	var names []string
	for i := range bulkDeleteWorkers*2 + 1 {
		name := fmt.Sprintf("S%02d", i)
		natstest.AddStream(t, js, name)
		names = append(names, name)
	}
	natstest.AddStream(t, js, "KEEP")
	refreshCache(t, b)

	result, err := b.DeleteStreams(connID, names)
	if err != nil {
		t.Fatal(err)
	}
	if result.Deleted != len(names) || len(result.Failed) != 0 {
		t.Errorf("got %+v, want %d deleted and no failures", result, len(names))
	}
	if result.Failed == nil {
		t.Error("Failed is nil; it must encode as [] rather than null")
	}
	// Also proves the cached list was invalidated.
	assertNames(t, streamNames(t, b), []string{"KEEP"})
}

func TestDeleteStreamsContinuesPastFailures(t *testing.T) {
	b, js := newTestBridge(t)
	natstest.AddStream(t, js, "A")
	natstest.AddStream(t, js, "B")
	refreshCache(t, b)

	result, err := b.DeleteStreams(connID, []string{"MISSING1", "A", "MISSING2", "B"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Deleted != 2 {
		t.Errorf("deleted %d, want 2", result.Deleted)
	}
	want := []models.BulkDeleteFailure{
		{Name: "MISSING1", Error: gonats.ErrStreamNotFound.Error()},
		{Name: "MISSING2", Error: gonats.ErrStreamNotFound.Error()},
	}
	if !slices.Equal(result.Failed, want) {
		t.Errorf("failures %+v, want %+v", result.Failed, want)
	}
	assertNames(t, streamNames(t, b), []string{})
}

func TestDeleteConsumers(t *testing.T) {
	b, js := newTestBridge(t)
	natstest.AddStream(t, js, "A", "w1", "w2")
	natstest.AddStream(t, js, "B", "w1", "w2")
	refreshCache(t, b)

	// "w1" exists on both streams; only the one on A may be deleted.
	result, err := b.DeleteConsumers(connID, []models.ConsumerRef{
		{StreamName: "A", Name: "w1"},
		{StreamName: "B", Name: "w2"},
		{StreamName: "B", Name: "missing"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Deleted != 2 {
		t.Errorf("deleted %d, want 2", result.Deleted)
	}
	want := []models.BulkDeleteFailure{{Name: "B/missing", Error: gonats.ErrConsumerNotFound.Error()}}
	if !slices.Equal(result.Failed, want) {
		t.Errorf("failures %+v, want %+v", result.Failed, want)
	}
	got, _ := searchConsumers(t, b, 0, 100, "")
	assertNames(t, got, []string{"A/w2", "B/w1"})
}

func TestBulkDeleteNotConnected(t *testing.T) {
	b := NewBridge(&config.TimeoutConfig{})
	if _, err := b.DeleteStreams("unknown", []string{"A"}); err == nil {
		t.Error("DeleteStreams: expected an error")
	}
	if _, err := b.DeleteConsumers("unknown", []models.ConsumerRef{{StreamName: "A", Name: "w1"}}); err == nil {
		t.Error("DeleteConsumers: expected an error")
	}
}

func TestSearchConsumers(t *testing.T) {
	b, js := newTestBridge(t)
	natstest.AddStream(t, js, "ORDERS", "w1", "w2")
	natstest.AddStream(t, js, "ALL_ORDERS", "w1")
	natstest.AddStream(t, js, "PAYMENTS", "billing")
	if _, err := js.AddConsumer("PAYMENTS", &gonats.ConsumerConfig{
		Durable: "filtered", AckPolicy: gonats.AckExplicitPolicy, FilterSubject: "subject-of-PAYMENTS.refund",
	}); err != nil {
		t.Fatal(err)
	}
	refreshCache(t, b)

	// ORDERS sorts after ALL_ORDERS, so these also check exact matches come first.
	orders := []string{"ORDERS/w1", "ORDERS/w2", "ALL_ORDERS/w1"}
	tests := []struct {
		name, search string
		want         []string
	}{
		{"full stream name", "ORDERS", orders},
		{"ignores case", "orders", orders},
		{"ignores surrounding spaces", "  ORDERS ", orders},
		{"part of stream name", "PAYM", []string{"PAYMENTS/billing", "PAYMENTS/filtered"}},
		{"consumer name", "billing", []string{"PAYMENTS/billing"}},
		{"filter subject", "refund", []string{"PAYMENTS/filtered"}},
		{"no match", "nothing", []string{}},
		{"only spaces lists everything", "  ", []string{"ALL_ORDERS/w1", "ORDERS/w1", "ORDERS/w2", "PAYMENTS/billing", "PAYMENTS/filtered"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, total := searchConsumers(t, b, 0, 100, tt.search)
			assertNames(t, got, tt.want)
			if total != len(tt.want) {
				t.Errorf("total %d, want %d", total, len(tt.want))
			}
		})
	}

	t.Run("paginates", func(t *testing.T) {
		first, total := searchConsumers(t, b, 0, 2, "ORDERS")
		second, _ := searchConsumers(t, b, 2, 2, "ORDERS")
		assertNames(t, first, orders[:2])
		assertNames(t, second, orders[2:])
		if total != 3 {
			t.Errorf("total %d, want 3", total)
		}
	})
}

// A search for a full stream name must reflect NATS, not the cached list.
func TestSearchByStreamNameBypassesStaleCache(t *testing.T) {
	b, js := newTestBridge(t)
	natstest.AddStream(t, js, "ORDERS", "old", "removed")
	natstest.AddStream(t, js, "EMPTY")
	refreshCache(t, b)

	natstest.AddConsumer(t, js, "ORDERS", "new")
	natstest.AddConsumer(t, js, "EMPTY", "first")
	if err := js.DeleteConsumer("ORDERS", "removed"); err != nil {
		t.Fatal(err)
	}

	stale, _ := searchConsumers(t, b, 0, 100, "")
	assertNames(t, stale, []string{"ORDERS/old", "ORDERS/removed"}) // precondition

	got, _ := searchConsumers(t, b, 0, 100, "orders")
	assertNames(t, got, []string{"ORDERS/new", "ORDERS/old"})
	got, _ = searchConsumers(t, b, 0, 100, "EMPTY")
	assertNames(t, got, []string{"EMPTY/first"})
}
