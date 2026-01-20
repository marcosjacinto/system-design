package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type worker struct {
	rdb           *redis.Client
	store         telemetryStore
	streamName    string
	groupName     string
	consumerName  string
	maxBatch      int64
	sleepDuration time.Duration
}

type telemetryStore interface {
	Insert(ctx context.Context, rows [][]any) error
}

type postgresStore struct {
	pool *pgxpool.Pool
}

func (p *postgresStore) Insert(ctx context.Context, rows [][]any) error {
	batch := &pgx.Batch{}
	for _, row := range rows {
		batch.Queue(
			"INSERT INTO telemetry (well_id, sensor, value, ts) VALUES ($1, $2, $3, $4)",
			row...,
		)
	}

	results := p.pool.SendBatch(ctx, batch)
	defer results.Close()

	for range rows {
		if _, err := results.Exec(); err != nil {
			return err
		}
	}

	return nil
}
func main() {
	redisAddr := getenv("REDIS_ADDR", "redis:6379")
	redisDB := getenvInt("REDIS_DB", 0)
	streamName := getenv("STREAM_NAME", "telemetry")
	groupName := getenv("CONSUMER_GROUP", "telemetry-group")
	consumerName := getenv("CONSUMER_NAME", "worker-1")
	maxBatch := int64(getenvInt("MAX_BATCH", 50))
	sleepDuration := time.Duration(getenvInt("SLEEP_MS", 200)) * time.Millisecond
	postgresDSN := getenv("POSTGRES_DSN", "postgresql://telemetry:telemetry@postgres:5432/telemetry")

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr, DB: redisDB})

	db, err := pgxpool.New(context.Background(), postgresDSN)
	if err != nil {
		log.Fatalf("failed to connect postgres: %v", err)
	}
	defer db.Close()

	store := &postgresStore{pool: db}

	w := &worker{
		rdb:           rdb,
		store:         store,
		streamName:    streamName,
		groupName:     groupName,
		consumerName:  consumerName,
		maxBatch:      maxBatch,
		sleepDuration: sleepDuration,
	}

	ensureGroup(context.Background(), rdb, streamName, groupName)

	log.Printf("starting worker group=%s consumer=%s", groupName, consumerName)
	for {
		if err := w.processOnce(context.Background()); err != nil {
			log.Printf("process error: %v", err)
		}
		time.Sleep(w.sleepDuration)
	}
}

func ensureGroup(ctx context.Context, rdb *redis.Client, stream, group string) {
	if err := rdb.XGroupCreateMkStream(ctx, stream, group, "0").Err(); err != nil {
		if !isBusyGroup(err) {
			log.Fatalf("failed to create group: %v", err)
		}
	}
}

func (w *worker) processOnce(ctx context.Context) error {
	streams, err := w.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    w.groupName,
		Consumer: w.consumerName,
		Streams:  []string{w.streamName, ">"},
		Count:    w.maxBatch,
		Block:    w.sleepDuration,
	}).Result()
	if err != nil && err != redis.Nil {
		return err
	}
	if len(streams) == 0 {
		return nil
	}

	for _, stream := range streams {
		rows := make([][]any, 0, len(stream.Messages))
		ids := make([]string, 0, len(stream.Messages))
		for _, msg := range stream.Messages {
			ids = append(ids, msg.ID)
			rows = append(rows, []any{
				msg.Values["well_id"],
				msg.Values["sensor"],
				msg.Values["value"],
				msg.Values["ts"],
			})
		}

		if err := w.store.Insert(ctx, rows); err != nil {
			return err
		}

		if err := w.rdb.XAck(ctx, w.streamName, w.groupName, ids...).Err(); err != nil {
			return err
		}

		log.Printf("flushed batch count=%d", len(ids))
	}

	return nil
}

func isBusyGroup(err error) bool {
	return err != nil && strings.Contains(err.Error(), "BUSYGROUP")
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
