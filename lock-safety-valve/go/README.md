# Safety Valve Locking (Go)

Go service that protects a well valve command using a Redis distributed lock with TTL.

## Run locally

```bash
cd go
make test
make run
```


## Run with Docker Compose

From the lab root:

```bash
docker compose up --build redis safety-valve-go
```

## Demo

```bash
curl -X POST http://localhost:8080/valves/well-1/close
```

If another lock is held, the service returns 409.
