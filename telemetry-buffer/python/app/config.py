import os
from functools import lru_cache
from typing import NamedTuple


def _get_env_int(name: str, default: int) -> int:
    value = os.getenv(name)
    if value is None:
        return default
    try:
        return int(value)
    except ValueError:
        return default


class Settings(NamedTuple):
    redis_url: str
    postgres_dsn: str
    stream_name: str
    consumer_group: str
    consumer_name: str
    max_batch: int
    sleep_ms: int


@lru_cache(maxsize=1)
def get_settings() -> Settings:
    return Settings(
        redis_url=os.getenv("REDIS_URL", "redis://redis:6379/0"),
        postgres_dsn=os.getenv(
            "POSTGRES_DSN",
            "postgresql://telemetry:telemetry@postgres:5432/telemetry",
        ),
        stream_name=os.getenv("STREAM_NAME", "telemetry"),
        consumer_group=os.getenv("CONSUMER_GROUP", "telemetry-group"),
        consumer_name=os.getenv("CONSUMER_NAME", "worker-1"),
        max_batch=_get_env_int("MAX_BATCH", 50),
        sleep_ms=_get_env_int("SLEEP_MS", 200),
    )
