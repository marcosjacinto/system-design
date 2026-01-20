# Telemetry Buffer (Python)

FastAPI ingestion API and worker that buffer telemetry in Redis Streams and drain to Postgres.

## Run locally (uv)

```bash
cd python
make install
make run
```

Worker (separate terminal):

```bash
cd python
make worker
```

## Tests

```bash
cd python
make test
```
