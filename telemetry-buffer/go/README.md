# Telemetry Buffer (Go)

Go ingestion API and worker that buffer telemetry in Redis Streams and drain to Postgres.

## Run locally

```bash
cd go
make test
make run-api
```

Worker (separate terminal):

```bash
cd go
make run-worker
```
