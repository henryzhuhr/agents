"""Durable work queue with explicit acknowledgement and dead lettering."""

from __future__ import annotations

import json
import logging
from collections.abc import AsyncIterator, Awaitable, Callable
from contextlib import asynccontextmanager
from typing import Any

import aio_pika
from aio_pika.abc import AbstractExchange, AbstractQueue

logger = logging.getLogger(__name__)


@asynccontextmanager
async def broker(
    url: str, name: str
) -> AsyncIterator[tuple[AbstractExchange, AbstractQueue]]:
    connection = await aio_pika.connect_robust(url, timeout=5)
    async with connection:
        channel = await connection.channel(
            publisher_confirms=True, on_return_raises=True
        )
        await channel.set_qos(prefetch_count=1)
        dead = await channel.declare_queue(name + ".dead", durable=True)
        queue = await channel.declare_queue(
            name,
            durable=True,
            arguments={
                "x-dead-letter-exchange": "",
                "x-dead-letter-routing-key": dead.name,
            },
        )
        yield channel.default_exchange, queue


async def publish(
    exchange: AbstractExchange, name: str, event_id: str, payload: dict[str, Any]
) -> None:
    if not event_id:
        raise ValueError("event_id is required")
    message = aio_pika.Message(
        json.dumps(payload, allow_nan=False).encode(),
        message_id=event_id,
        content_type="application/json",
        delivery_mode=aio_pika.DeliveryMode.PERSISTENT,
    )
    await exchange.publish(message, routing_key=name, mandatory=True, timeout=5)


async def consume(
    queue: AbstractQueue,
    handle: Callable[[str, dict[str, Any]], Awaitable[None]],
    *,
    once: bool = False,
) -> None:
    async with queue.iterator() as messages:
        async for message in messages:
            try:
                data = json.loads(message.body)
                if not message.message_id or not isinstance(data, dict):
                    raise ValueError("invalid event")
            except ValueError as exc:
                logger.warning(
                    "Dead-lettering invalid RabbitMQ event message_id=%s error=%s",
                    message.message_id,
                    type(exc).__name__,
                )
                await message.reject(requeue=False)
            else:
                try:
                    await handle(message.message_id, data)
                except (TimeoutError, ConnectionError) as exc:
                    logger.warning(
                        "Dead-lettering RabbitMQ event message_id=%s error=%s",
                        message.message_id,
                        type(exc).__name__,
                    )
                    await message.reject(requeue=False)
                else:
                    await message.ack()
            if once:
                return
