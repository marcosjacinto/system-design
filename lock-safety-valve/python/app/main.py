import asyncio
import logging
from typing import Dict

from fastapi import FastAPI, HTTPException
import redis

from app.config import get_settings
from app.lock import acquire_lock, release_lock

app = FastAPI(title="Safety Valve Control")
logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s %(levelname)s %(name)s %(message)s",
)
logger = logging.getLogger("safety-valve-python")


def _build_lock_key(well_id: str) -> str:
    return f"lock:valve:{well_id}"


def get_redis_client() -> redis.Redis:
    if not hasattr(app.state, "redis"):
        settings = get_settings()
        app.state.redis = redis.Redis.from_url(settings.redis_url)
    return app.state.redis


@app.post("/valves/{well_id}/close")
async def close_valve(well_id: str) -> Dict[str, str]:
    settings = get_settings()
    client = get_redis_client()
    lock_key = _build_lock_key(well_id)

    logger.info("Close request received", extra={"well_id": well_id})
    acquired, token = acquire_lock(client, lock_key, settings.lock_ttl_seconds)
    if not acquired:
        logger.warning("Lock already held", extra={"well_id": well_id})
        raise HTTPException(status_code=409, detail="Valve is locked")

    try:
        logger.info(
            "Lock acquired, simulating valve close",
            extra={"well_id": well_id, "ttl_seconds": settings.lock_ttl_seconds},
        )
        await asyncio.sleep(settings.operation_ms / 1000)
        logger.info("Valve closed", extra={"well_id": well_id})
        return {"status": "closed", "well_id": well_id}
    finally:
        released = release_lock(client, lock_key, token)
        logger.info(
            "Lock released",
            extra={"well_id": well_id, "released": released},
        )


@app.get("/health")
def health() -> Dict[str, str]:
    return {"status": "ok"}
