import os

import fakeredis
from fastapi.testclient import TestClient

os.environ["OPERATION_MS"] = "0"

from app.main import app  # noqa: E402
from app.lock import acquire_lock
from app.main import _build_lock_key


def _setup_fake_redis():
    fake = fakeredis.FakeRedis()
    app.state.redis = fake
    return fake


def test_close_valve_success():
    _setup_fake_redis()
    client = TestClient(app)

    response = client.post("/valves/well-1/close")
    assert response.status_code == 200
    assert response.json()["status"] == "closed"


def test_close_valve_conflict_when_locked():
    fake = _setup_fake_redis()
    lock_key = _build_lock_key("well-1")
    acquired, token = acquire_lock(fake, lock_key, ttl_seconds=10)
    assert acquired

    client = TestClient(app)
    response = client.post("/valves/well-1/close")
    assert response.status_code == 409
    assert response.json()["detail"] == "Valve is locked"

    # release lock to avoid side effects
    fake.delete(lock_key)
    assert token
