import logging
import time
from typing import List, Tuple

from app.config import get_settings
from app.db import get_connection, insert_telemetry
from app.redis_client import get_client

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s %(levelname)s %(name)s %(message)s",
)
logger = logging.getLogger("telemetry-worker-python")


def _ensure_group(client, stream: str, group: str) -> None:
    try:
        client.xgroup_create(stream, group, id="0", mkstream=True)
        logger.info("created consumer group", extra={"group": group})
    except Exception as exc:
        if "BUSYGROUP" in str(exc):
            return
        raise


def _parse_entries(entries) -> List[Tuple[str, str, float, str]]:
    rows = []
    for _, fields in entries:
        rows.append(
            (
                fields["well_id"],
                fields["sensor"],
                float(fields["value"]),
                fields["ts"],
            )
        )
    return rows


def process_once(client, settings) -> int:
    result = client.xreadgroup(
        settings.consumer_group,
        settings.consumer_name,
        {settings.stream_name: ">"},
        count=settings.max_batch,
        block=settings.sleep_ms,
    )

    if not result:
        return 0

    processed = 0
    for stream_name, entries in result:
        rows = _parse_entries(entries)
        if not rows:
            continue
        conn = get_connection(settings.postgres_dsn)
        insert_telemetry(conn, rows)
        conn.close()

        entry_ids = [entry_id for entry_id, _ in entries]
        client.xack(stream_name, settings.consumer_group, *entry_ids)
        processed += len(entry_ids)
        logger.info(
            "flushed batch",
            extra={"count": len(entry_ids), "stream": stream_name},
        )

    time.sleep(settings.sleep_ms / 1000)
    return processed


def run() -> None:
    settings = get_settings()
    client = get_client(settings.redis_url)
    _ensure_group(client, settings.stream_name, settings.consumer_group)

    while True:
        process_once(client, settings)


if __name__ == "__main__":
    run()
