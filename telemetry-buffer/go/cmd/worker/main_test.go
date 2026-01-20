package main

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

type fakeStore struct {
	rows [][]any
}

func (f *fakeStore) Insert(_ context.Context, rows [][]any) error {
	f.rows = append(f.rows, rows...)
	return nil
}

func TestProcessOnce(t *testing.T) {
	mredis := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mredis.Addr()})

	stream := "telemetry"
	group := "telemetry-group"

	ensureGroup(context.Background(), rdb, stream, group)

	_, err := rdb.XAdd(context.Background(), &redis.XAddArgs{
		Stream: stream,
		Values: map[string]any{
			"well_id": "well-1",
			"sensor":  "pressure",
			"value":   99.9,
			"ts":      "2024-01-01T00:00:00Z",
		},
	}).Result()
	if err != nil {
		t.Fatalf("xadd failed: %v", err)
	}

	store := &fakeStore{}
	w := &worker{
		rdb:           rdb,
		store:         store,
		streamName:    stream,
		groupName:     group,
		consumerName:  "worker-1",
		maxBatch:      10,
		sleepDuration: 1 * time.Millisecond,
	}

	if err := w.processOnce(context.Background()); err != nil {
		t.Fatalf("process error: %v", err)
	}

	if len(store.rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(store.rows))
	}
}
