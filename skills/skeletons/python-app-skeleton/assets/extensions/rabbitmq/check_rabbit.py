"""Run outside src/ against an isolated development broker; replace python_service."""

import asyncio
import os
from uuid import uuid4

from python_service.rabbit_io import broker, consume, publish


async def check():
    name = "probe-" + uuid4().hex
    seen = []

    async def receive(key, data):
        seen.append((key, data))

    async def fail(key, data):
        raise TimeoutError

    async with broker(os.environ["AMQP_URL"], name) as (exchange, queue):
        channel = queue.channel
        dead = await channel.get_queue(name + ".dead")
        try:
            await publish(exchange, name, "a", {"n": 1})
            await consume(queue, receive, once=True)
            assert seen == [("a", {"n": 1})]
            await publish(exchange, name, "b", {})
            await consume(queue, fail, once=True)
            async with dead.iterator() as messages:
                msg = await anext(messages)
                assert msg.message_id == "b"
                await msg.ack()
        finally:
            await queue.delete(if_unused=False)
            await dead.delete(if_unused=False)


if __name__ == "__main__":
    asyncio.run(asyncio.wait_for(check(), timeout=30))
