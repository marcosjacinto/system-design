import logging
from typing import Dict

from fastapi import FastAPI
from pydantic import BaseModel, Field

from app.config import get_settings
from app.redis_client import get_client
from app.db import get_connection

app = FastAPI(title="Telemetry Buffer API")
logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s %(levelname)s %(name)s %(message)s",
)
logger = logging.getLogger("telemetry-api-python")


class TelemetryIn(BaseModel):
    well_id: str = Field(..., min_length=1)
    sensor: str = Field(..., min_length=1)
    value: float
    ts: str


@app.post("/telemetry")
async def ingest(payload: TelemetryIn) -> Dict[str, str]:
    settings = get_settings()
    client = get_client(settings.redis_url)

    entry_id = client.xadd(
        settings.stream_name,
        {
            "well_id": payload.well_id,
            "sensor": payload.sensor,
            "value": payload.value,
            "ts": payload.ts,
        },
    )
    logger.info("enqueued telemetry", extra={"entry_id": entry_id})
    return {"status": "queued", "entry_id": entry_id}


@app.get("/status")
def status() -> Dict[str, int]:
    settings = get_settings()
    client = get_client(settings.redis_url)
    stream_len = client.xlen(settings.stream_name)

    conn = get_connection(settings.postgres_dsn)
    with conn.cursor() as cur:
        cur.execute("SELECT COUNT(*) FROM telemetry")
        row_count = int(cur.fetchone()[0])
    conn.close()

    return {"stream_len": stream_len, "rows": row_count}


@app.get("/health")
def health() -> Dict[str, str]:
    return {"status": "ok"}
