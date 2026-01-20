package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const unlockScript = `if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
else
    return 0
end`

type server struct {
	rdb            *redis.Client
	lockTTL        time.Duration
	operationDelay time.Duration
}

func main() {
	addr := getenv("REDIS_ADDR", "redis:6379")
	db := getenvInt("REDIS_DB", 0)
	lockTTL := time.Duration(getenvInt("LOCK_TTL_SECONDS", 10)) * time.Second
	operationDelay := time.Duration(getenvInt("OPERATION_MS", 200)) * time.Millisecond
	port := getenv("PORT", "8080")

	rdb := redis.NewClient(&redis.Options{Addr: addr, DB: db})

	srv := &server{rdb: rdb, lockTTL: lockTTL, operationDelay: operationDelay}

	r := chi.NewRouter()
	r.Post("/valves/{wellID}/close", srv.handleClose)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	http.ListenAndServe(":"+port, r)
}

func (s *server) handleClose(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	wellID := chi.URLParam(r, "wellID")
	lockKey := "lock:valve:" + wellID
	token := uuid.NewString()

	acquired, err := s.rdb.SetNX(ctx, lockKey, token, s.lockTTL).Result()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "redis error"})
		return
	}
	if !acquired {
		writeJSON(w, http.StatusConflict, map[string]string{"detail": "Valve is locked"})
		return
	}

	defer func() {
		_ = s.rdb.Eval(ctx, unlockScript, []string{lockKey}, token).Err()
	}()

	time.Sleep(s.operationDelay)
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed", "well_id": wellID})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getenvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
