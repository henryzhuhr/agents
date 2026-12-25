"""One Kafka consumer per process. Use a dedicated dead-letter topic."""

from __future__ import annotations

import json
import logging
from collections.abc import AsyncIterator, Awaitable, Callable
from contextlib import asynccontextmanager
from typing import Any

from aiokafka import AIOKafkaConsumer, AIOKafkaProducer, TopicPartition

logger = logging.getLogger(__name__)


@asynccontextmanager
async def producer(servers: str) -> AsyncIterator[AIOKafkaProducer]:
    async with AIOKafkaProducer(
        bootstrap_servers=servers, enable_idempotence=True
    ) as client:
        yield client


async def publish(
    client: AIOKafkaProducer, topic: str, event_id: str, payload: dict[str, Any]
) -> None:
    if not event_id:
        raise ValueError("event_id is required")
    value = json.dumps(payload, allow_nan=False).encode()
    await client.send_and_wait(topic, value, key=event_id.encode())


async def consume(
    servers: str,
    topic: str,
    group: str,
    handle: Callable[[str, dict[str, Any]], Awaitable[None]],
    *,
    once: bool = False,
) -> None:
    consumer = AIOKafkaConsumer(
        topic,
        bootstrap_servers=servers,
        group_id=group,
        enable_auto_commit=False,
        auto_offset_reset="earliest",
    )
    async with consumer, producer(servers) as client:
        async for record in consumer:
            try:
                key = (record.key or b"").decode()
                data = json.loads(record.value or b"")
                if not key or not isinstance(data, dict):
                    raise ValueError("invalid event")
            except ValueError:
                logger.warning(
                    "Dead-lettering invalid Kafka event topic=%s partition=%d offset=%d",
                    record.topic,
                    record.partition,
                    record.offset,
                )
                await client.send_and_wait(
                    topic + ".dead", record.value or b"", key=record.key
                )
            else:
                await handle(key, data)
            partition = TopicPartition(record.topic, record.partition)
            await consumer.commit({partition: record.offset + 1})
            if once:
                return
