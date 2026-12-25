"""Run one cooperative task at a time."""

from __future__ import annotations

import argparse
import asyncio
import logging
import math
import signal
from collections.abc import Sequence
from contextlib import suppress

logger = logging.getLogger(__name__)


async def run_task() -> None:
    print("tick", flush=True)


async def execute(timeout: float, retries: int, stop: asyncio.Event) -> bool:
    for attempt in range(retries + 1):
        try:
            async with asyncio.timeout(timeout):
                await run_task()
            return True
        except (TimeoutError, ConnectionError):
            logger.exception("Transient failure on attempt %d", attempt + 1)
            if attempt == retries:
                return False
            try:
                await asyncio.wait_for(stop.wait(), 2 ** min(attempt, 5))
                return False
            except TimeoutError:
                pass
        except Exception:
            logger.exception("Task failed")
            return False
    return False


async def serve(args: argparse.Namespace) -> int:
    stop = asyncio.Event()
    loop = asyncio.get_running_loop()
    for sig in (signal.SIGINT, signal.SIGTERM):
        with suppress(NotImplementedError):
            loop.add_signal_handler(sig, stop.set)
    while not stop.is_set():
        success = await execute(args.timeout, args.retries, stop)
        if args.once:
            return 0 if success else 1
        try:
            await asyncio.wait_for(stop.wait(), args.interval)
        except TimeoutError:
            continue
    return 0


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Run a periodic task")
    parser.add_argument("--once", action="store_true")
    parser.add_argument("--interval", type=float, default=5)
    parser.add_argument("--timeout", type=float, default=30)
    parser.add_argument("--retries", type=int, default=0)
    args = parser.parse_args(argv)
    if not all(math.isfinite(v) and v > 0 for v in (args.interval, args.timeout)):
        parser.error("interval and timeout must be finite positive seconds")
    if args.retries < 0:
        parser.error("retries must be non-negative")
    logging.basicConfig(level=logging.INFO)
    return asyncio.run(serve(args))
