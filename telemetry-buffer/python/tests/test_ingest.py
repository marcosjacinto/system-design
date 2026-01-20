import os

import fakeredis
from fastapi.testclient import TestClient

os.environ["STREAM_NAME"] = "telemetry-test"

from app import main  # noqa: E402


def test_ingest_enqueues_stream():
    fake = fakeredis.FakeRedis(decode_responses=True)

    def fake_client(_: str):
        return fake

    main.get_client = fake_client
    client = TestClient(main.app)

    payload = {
        "well_id": "well-1",
        "sensor": "pressure",
        "value": 123.4,
        "ts": "2024-01-01T00:00:00Z",
    }

    response = client.post("/telemetry", json=payload)
    assert response.status_code == 200

    assert fake.xlen("telemetry-test") == 1
