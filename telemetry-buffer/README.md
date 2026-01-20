# Lab 2: Telemetry Storm Buffer

This lab demonstrates how Redis Streams absorb telemetry bursts and a worker drains them into Postgres at a controlled rate.

## Components

- Redis: telemetry buffer (Streams).
- Postgres: storage sink.
- Python API + worker.
- Go API + worker.

## Run (Docker Compose)

Python stack:

```bash
make up-python
```

Go stack:

```bash
make up-go
```

## Demo Script

Assumes services are already running. Default is the Python API at `http://localhost:8000`.

```bash
./scripts/test.sh
```

To target the Go API:

```bash
BASE_URL=http://localhost:8080 ./scripts/test.sh
```

## Tests

Python:

```bash
cd python
uv venv
source .venv/bin/activate
uv pip install -e .[dev]
pytest
```

Go:

```bash
cd go
go test ./...
```
