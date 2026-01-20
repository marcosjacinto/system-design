import secrets
from typing import Tuple

import redis


UNLOCK_SCRIPT = """
if redis.call('GET', KEYS[1]) == ARGV[1] then
    return redis.call('DEL', KEYS[1])
else
    return 0
end
""".strip()


def acquire_lock(
    client: redis.Redis,
    key: str,
    ttl_seconds: int,
) -> Tuple[bool, str]:
    token = secrets.token_hex(16)
    acquired = bool(client.set(key, token, nx=True, ex=ttl_seconds))
    return acquired, token


def release_lock(client: redis.Redis, key: str, token: str) -> bool:
    result = client.eval(UNLOCK_SCRIPT, 1, key, token)
    return bool(result)
