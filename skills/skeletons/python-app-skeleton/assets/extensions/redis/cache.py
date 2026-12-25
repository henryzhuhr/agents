"""Standalone async Redis access with bounded I/O and explicit TTL."""

import asyncio
import os
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from uuid import uuid4

from redis.asyncio import Redis
from redis.asyncio.retry import Retry
from redis.backoff import NoBackoff


@asynccontextmanager
async def cache() -> AsyncIterator[Redis]:
    client = Redis.from_url(
        os.environ["REDIS_URL"],
        decode_responses=True,
        socket_connect_timeout=2,
        socket_timeout=2,
        max_connections=16,
        retry=Retry(NoBackoff(), 0),
    )
    try:
        await client.ping()
        yield client
    finally:
        await client.aclose()


async def probe() -> None:
    key = f"probe:{uuid4().hex}"
    async with cache() as client:
        if not await client.set(key, "ready", ex=30, nx=True):
            raise RuntimeError("Redis probe key already exists")
        try:
            if await client.get(key) != "ready" or await client.ttl(key) <= 0:
                raise RuntimeError("Redis read or expiration check failed")
        finally:
            await client.delete(key)


if __name__ == "__main__":
    asyncio.run(probe())
