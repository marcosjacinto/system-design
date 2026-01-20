.PHONY: venv install run worker test

venv:
	uv venv

install: venv
	uv pip install -e .[dev]

run:
	uvicorn app.main:app --reload --port 8000

worker:
	python -m app.worker

test: venv
	uv pip install -e .[dev]
	pytest
