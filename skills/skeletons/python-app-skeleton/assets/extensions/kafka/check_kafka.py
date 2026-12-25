"""Run outside src/ against a disposable development broker; replace python_service."""

import asyncio
import os
from uuid import uuid4

from aiokafka import AIOKafkaConsumer
from aiokafka.admin import AIOKafkaAdminClient, NewTopic
from python_service.kafka_io import consume, producer, publish


async def check():
    servers = os.environ["KAFKA_BOOTSTRAP_SERVERS"]
    topic = "probe-" + uuid4().hex
    topics = [topic, topic + ".dead"]
    seen = []

    async def receive(key, data):
        seen.append((key, data))

    admin = AIOKafkaAdminClient(bootstrap_servers=servers)
    try:
        await admin.start()
        await admin.create_topics([NewTopic(name, 1, 1) for name in topics])
        try:
            async with producer(servers) as client:
                await publish(client, topic, "a", {"n": 1})
                await client.send_and_wait(topic, b"invalid", key=b"b")
            await consume(servers, topic, topic, receive, once=True)
            await consume(servers, topic, topic, receive, once=True)
            assert seen == [("a", {"n": 1})]
            async with AIOKafkaConsumer(
                topics[1],
                bootstrap_servers=servers,
                auto_offset_reset="earliest",
                enable_auto_commit=False,
            ) as dead:
                assert (await dead.getone()).value == b"invalid"
        finally:
            await admin.delete_topics(topics)
    finally:
        await admin.close()


if __name__ == "__main__":
    asyncio.run(asyncio.wait_for(check(), timeout=45))
