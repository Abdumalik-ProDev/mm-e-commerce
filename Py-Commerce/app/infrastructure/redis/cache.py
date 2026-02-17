from __future__ import annotations

import json

from redis.asyncio.client import Redis


class RedisJSONCache:
    def __init__(self, redis: Redis) -> None:
        self.redis = redis

    async def get_json(self, key: str) -> dict | list | None:
        raw = await self.redis.get(key)
        if raw is None:
            return None
        return json.loads(raw)

    async def set_json(self, key: str, value: dict | list, ttl_seconds: int) -> None:
        await self.redis.set(key, json.dumps(value, default=str), ex=ttl_seconds)

    async def delete(self, key: str) -> None:
        await self.redis.delete(key)


class RedisRefreshTokenBlocklist:
    def __init__(self, redis: Redis) -> None:
        self.redis = redis

    async def add(self, jti: str, ttl_seconds: int) -> None:
        await self.redis.set(f"refresh:blacklist:{jti}", "1", ex=ttl_seconds)

    async def contains(self, jti: str) -> bool:
        return bool(await self.redis.exists(f"refresh:blacklist:{jti}"))


class RedisReservationStore:
    def __init__(self, redis: Redis) -> None:
        self.redis = redis

    async def mark_reservation(self, reservation_id: str, ttl_seconds: int) -> None:
        await self.redis.set(f"inventory:reservation:{reservation_id}", "active", ex=ttl_seconds)

    async def is_active(self, reservation_id: str) -> bool:
        return bool(await self.redis.exists(f"inventory:reservation:{reservation_id}"))
