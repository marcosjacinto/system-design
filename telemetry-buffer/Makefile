.PHONY: up-python up-go down test

up-python:
	docker compose up --build redis postgres telemetry-api-python telemetry-worker-python

up-go:
	docker compose up --build redis postgres telemetry-api-go telemetry-worker-go

down:
	docker compose down

test:
	./scripts/test.sh
