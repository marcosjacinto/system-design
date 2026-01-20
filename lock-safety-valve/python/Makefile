.PHONY: venv install test run

venv:
	uv venv

install: venv
	uv pip install -e .[dev]

run:
	uvicorn app.main:app --reload --port 8000

test: venv
	uv pip install -e .[dev]
	pytest
