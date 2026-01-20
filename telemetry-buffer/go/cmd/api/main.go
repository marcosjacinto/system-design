package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type server struct {
	rdb        *redis.Client
	db         *pgxpool.Pool
	streamName string
}

type telemetryIn struct {
	WellID string  `json:"well_id"`
	Sensor string  `json:"sensor"`
	Value  float64 `json:"value"`
	TS     string  `json:"ts"`
}

func main() {
	port := getenv("PORT", "8080")
	redisAddr := getenv("REDIS_ADDR", "redis:6379")
	redisDB := getenvInt("REDIS_DB", 0)
	streamName := getenv("STREAM_NAME", "telemetry")
	postgresDSN := getenv("POSTGRES_DSN", "postgresql://telemetry:telemetry@postgres:5432/telemetry")

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr, DB: redisDB})

	db, err := pgxpool.New(context.Background(), postgresDSN)
	if err != nil {
		log.Fatalf("failed to connect postgres: %v", err)
	}
	defer db.Close()

	srv := &server{rdb: rdb, db: db, streamName: streamName}

	r := chi.NewRouter()
	r.Post("/telemetry", srv.handleIngest)
	r.Get("/status", srv.handleStatus)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	log.Printf("starting api on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func (s *server) handleIngest(w http.ResponseWriter, r *http.Request) {
	var payload telemetryIn
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	entryID, err := s.rdb.XAdd(r.Context(), &redis.XAddArgs{
		Stream: s.streamName,
		Values: map[string]any{
			"well_id": payload.WellID,
			"sensor":  payload.Sensor,
			"value":   payload.Value,
			"ts":      payload.TS,
		},
	}).Result()
	if err != nil {
		log.Printf("redis xadd failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "redis error"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "queued", "entry_id": entryID})
}

func (s *server) handleStatus(w http.ResponseWriter, r *http.Request) {
	streamLen, err := s.rdb.XLen(r.Context(), s.streamName).Result()
	if err != nil {
		log.Printf("redis xlen failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "redis error"})
		return
	}

	var count int64
	if err := s.db.QueryRow(r.Context(), "SELECT COUNT(*) FROM telemetry").Scan(&count); err != nil {
		log.Printf("postgres count failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "postgres error"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"stream_len": streamLen, "rows": count})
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
