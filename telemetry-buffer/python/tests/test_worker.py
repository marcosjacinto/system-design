import fakeredis

from app.config import Settings
from app import worker


def test_process_once_acks_entries(monkeypatch):
    fake = fakeredis.FakeRedis(decode_responses=True)
    stream = "telemetry"
    group = "telemetry-group"

    fake.xgroup_create(stream, group, id="0", mkstream=True)

    fake.xadd(
        stream,
        {
            "well_id": "well-1",
            "sensor": "pressure",
            "value": "99.9",
            "ts": "2024-01-01T00:00:00Z",
        },
    )

    inserted = []

    class DummyConn:
        def close(self):
            return None

    def fake_get_connection(_: str):
        return DummyConn()

    def fake_insert_telemetry(_conn, rows):
        inserted.extend(rows)

    monkeypatch.setattr(worker, "get_connection", fake_get_connection)
    monkeypatch.setattr(worker, "insert_telemetry", fake_insert_telemetry)

    settings = Settings(
        redis_url="redis://unused",
        postgres_dsn="postgresql://unused",
        stream_name=stream,
        consumer_group=group,
        consumer_name="worker-1",
        max_batch=10,
        sleep_ms=1,
    )

    processed = worker.process_once(fake, settings)
    assert processed == 1
    assert len(inserted) == 1
