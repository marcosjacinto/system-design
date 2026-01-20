# Lab 1: Distributed Locking - Safety Valve Control

This lab demonstrates how a Redis distributed lock prevents conflicting commands against the same well valve. It shows the failure mode (double command) and the fix (lock with TTL).

## Components

- Redis: distributed lock backend.
- Python service: FastAPI implementation.
- Go service: standard net/http implementation.

## Run (Docker Compose)

```bash
docker compose up --build redis safety-valve-python
```

Or for Go:

```bash
docker compose up --build redis safety-valve-go
```

You can also use the Makefile:

```bash
make up-python
```

Or:

```bash
make up-go
```

## Demo

```bash
curl -X POST http://localhost:8000/valves/well-1/close
```

Issue concurrent requests to the same well and observe that only one succeeds; the rest return 409.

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

All-in-one script (assumes services are already running):

```bash
./scripts/test.sh
```
