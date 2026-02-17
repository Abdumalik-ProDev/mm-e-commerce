from __future__ import annotations

from collections.abc import AsyncIterator

from redis.asyncio import Redis
from redis.asyncio.client import Redis as RedisType

from app.core.config import Settings

_redis: RedisType | None = None


def init_redis(settings: Settings) -> RedisType:
    global _redis
    _redis = Redis.from_url(settings.redis_url, decode_responses=True)
    return _redis


def get_redis() -> RedisType:
    if _redis is None:
        raise RuntimeError("Redis not initialized")
    return _redis


async def close_redis() -> None:
    if _redis is not None:
        await _redis.close()


async def redis_dependency() -> AsyncIterator[RedisType]:
    yield get_redis()
