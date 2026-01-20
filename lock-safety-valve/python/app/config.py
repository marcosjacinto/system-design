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
    lock_ttl_seconds: int
    operation_ms: int


@lru_cache(maxsize=1)
def get_settings() -> Settings:
    return Settings(
        redis_url=os.getenv("REDIS_URL", "redis://redis:6379/0"),
        lock_ttl_seconds=_get_env_int("LOCK_TTL_SECONDS", 10),
        operation_ms=_get_env_int("OPERATION_MS", 200),
    )
