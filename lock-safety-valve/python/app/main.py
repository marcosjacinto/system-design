import asyncio
from typing import Dict

from fastapi import FastAPI, HTTPException
import redis

from app.config import get_settings
from app.lock import acquire_lock, release_lock

app = FastAPI(title="Safety Valve Control")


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

    acquired, token = acquire_lock(client, lock_key, settings.lock_ttl_seconds)
    if not acquired:
        raise HTTPException(status_code=409, detail="Valve is locked")

    try:
        await asyncio.sleep(settings.operation_ms / 1000)
        return {"status": "closed", "well_id": well_id}
    finally:
        release_lock(client, lock_key, token)


@app.get("/health")
def health() -> Dict[str, str]:
    return {"status": "ok"}
