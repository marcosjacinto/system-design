package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
)

func TestCloseValveSuccess(t *testing.T) {
	mredis := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mredis.Addr()})

	srv := &server{rdb: client, lockTTL: 10 * time.Second, operationDelay: 0}

	r := chi.NewRouter()
	r.Post("/valves/{wellID}/close", srv.handleClose)

	req := httptest.NewRequest(http.MethodPost, "/valves/well-1/close", nil)
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
}

func TestCloseValveConflict(t *testing.T) {
	mredis := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mredis.Addr()})

	srv := &server{rdb: client, lockTTL: 10 * time.Second, operationDelay: 0}
	lockKey := "lock:valve:well-1"
	if err := client.Set(context.Background(), lockKey, "token", 10*time.Second).Err(); err != nil {
		t.Fatalf("failed to seed lock: %v", err)
	}

	r := chi.NewRouter()
	r.Post("/valves/{wellID}/close", srv.handleClose)

	req := httptest.NewRequest(http.MethodPost, "/valves/well-1/close", nil)
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)
	if resp.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.Code)
	}
}
