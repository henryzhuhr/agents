"""Optional retry policy for idempotent handlers."""

from __future__ import annotations

import asyncio
from collections.abc import Awaitable, Callable
from typing import Any


def with_retry(
    handle: Callable[[str, dict[str, Any]], Awaitable[None]],
) -> Callable[[str, dict[str, Any]], Awaitable[None]]:
    async def run(event_id: str, payload: dict[str, Any]) -> None:
        for attempt in range(3):
            try:
                async with asyncio.timeout(5):
                    await handle(event_id, payload)
                return
            except (TimeoutError, ConnectionError):
                if attempt == 2:
                    raise
                await asyncio.sleep(2**attempt)

    return run
