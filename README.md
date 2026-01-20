# Well-Lab System Design Implementations

This repository will host a set of reproducible labs that translate common system-design patterns into oil-and-gas well operations. Each lab will have:
- A Python implementation using FastAPI.
- A Go implementation when feasible.
- Dockerfiles and docker-compose for local reproducibility.
- Tests for each implementation.
- A dedicated git branch per lab.
- A README specific to the lab with setup and demo steps.
- A Makefile and a test script that uses docker-compose for lab validation.

## Planned Labs (Mapped to the Concepts)

1. **Distributed Locking: Safety Valve Control**
   - Prevent conflicting actuator commands on the same well/valve.
   - Use Redis locks with TTL.
   - Demonstrate race conditions and resolution.

2. **Ingestion Backpressure: Telemetry Storm Buffer**
   - Protect Postgres from burst sensor data ingestion.
   - Use Redis Streams or Sorted Sets as a buffer.
   - Background worker drains at a controlled rate.

3. **Search Optimization: Daily Drilling Reports (DDR)**
   - Compare SQL LIKE vs. Elasticsearch full-text search.
   - Demonstrate inverted indexes and fuzzy matching.

4. **Real-time Updates: Live Rig Dashboard (SSE)**
   - Push real-time telemetry to clients.
   - Demonstrate SSE vs. polling impact.

5. **Change Data Capture: Digital Twin Sync**
   - Keep Postgres source-of-truth synchronized with Elasticsearch.
   - Simulate CDC/outbox patterns.

## Repository Structure (Planned)

```
/lock-safety-valve
  /python
  /go
/telemetry-buffer
  /python
  /go
/ddr-search
  /python
  /go
/rig-dashboard-sse
  /python
  /go
/digital-twin-cdc
  /python
  /go
```

Each lab will include:
- `Dockerfile` for each app.
- `docker-compose.yml` for the lab environment.
- Tests (Python with `pytest`, Go with `go test`).
- README with setup and demo steps.

## Branch Plan

Each lab will be developed on its own branch:
- `lab-lock-safety-valve`
- `lab-telemetry-buffer`
- `lab-ddr-search`
- `lab-rig-dashboard-sse`
- `lab-digital-twin-cdc`

## Implementation Plan

1. **Bootstrap repo**
   - Add top-level docs and ensure conventions (Python via `uv`, Go modules).

2. **Lab build-out (one by one)**
   - Scaffold Python and Go services.
   - Add Dockerfiles and docker-compose.
   - Add tests and demo scripts.

3. **Documentation & teaching flow**
   - Each lab README explains the failure case and the fix.
   - Include reproducible test/demo commands.

## Environment Notes

- Python environments are managed with `uv`.
- Docker Compose is the standard for labs.
- Semantic commits will be used when you request a commit.
- No pushes will be made unless explicitly requested.
