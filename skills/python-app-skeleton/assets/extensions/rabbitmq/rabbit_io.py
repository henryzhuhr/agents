"""Durable work queue with explicit acknowledgement and dead lettering."""

import json
from collections.abc import Awaitable, Callable
from contextlib import asynccontextmanager

import aio_pika


@asynccontextmanager
async def broker(url: str, name: str):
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


async def publish(exchange, name: str, event_id: str, payload: dict) -> None:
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
    queue, handle: Callable[[str, dict], Awaitable[None]], *, once: bool = False
) -> None:
    async with queue.iterator() as messages:
        async for message in messages:
            try:
                data = json.loads(message.body)
                if not message.message_id or not isinstance(data, dict):
                    raise ValueError("invalid event")
            except ValueError:
                await message.reject(requeue=False)
            else:
                try:
                    await handle(message.message_id, data)
                except (TimeoutError, ConnectionError):
                    await message.reject(requeue=False)
                else:
                    await message.ack()
            if once:
                return
