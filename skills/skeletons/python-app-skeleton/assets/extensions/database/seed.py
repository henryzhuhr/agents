"""Run only against a migrated development database."""

import asyncio

from python_service.database import database, users
from sqlalchemy import insert


async def seed():
    async with database() as reader:
        if await reader.get(1) is None:
            async with reader.sessions.begin() as session:
                await session.execute(insert(users).values(id=1, name="Alice"))


if __name__ == "__main__":
    asyncio.run(seed())
