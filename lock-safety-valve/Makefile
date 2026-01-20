.PHONY: up-python up-go down test

up-python:
	docker compose up --build redis safety-valve-python

up-go:
	docker compose up --build redis safety-valve-go

down:
	docker compose down

test:
	./scripts/test.sh
