# Safety Valve Locking (Python)

FastAPI service that protects a well valve command using a Redis distributed lock with TTL.

## Run locally (uv)

```bash
cd python
make install
make run
```

## Run with Docker Compose

From the lab root:

```bash
docker compose up --build redis safety-valve-python
```

## Demo

```bash
curl -X POST http://localhost:8000/valves/well-1/close
```

If another lock is held, the service returns 409.

## Tests

```bash
cd python
make test
```
