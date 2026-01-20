package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
)

func TestIngestQueuesEntry(t *testing.T) {
	mredis := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mredis.Addr()})

	srv := &server{rdb: rdb, streamName: "telemetry"}
	r := chi.NewRouter()
	r.Post("/telemetry", srv.handleIngest)

	payload := []byte(`{"well_id":"well-1","sensor":"pressure","value":12.3,"ts":"2024-01-01T00:00:00Z"}`)
	req := httptest.NewRequest(http.MethodPost, "/telemetry", bytes.NewReader(payload))
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}

	if got := rdb.XLen(req.Context(), "telemetry").Val(); got != 1 {
		t.Fatalf("expected 1 entry, got %d", got)
	}
}
