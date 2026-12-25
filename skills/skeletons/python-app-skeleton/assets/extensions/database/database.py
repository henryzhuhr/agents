"""Async SQLAlchemy user reader. Install alongside users.py."""

from __future__ import annotations

import asyncio
import os
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from pathlib import Path

from sqlalchemy import BigInteger, Column, MetaData, String, Table, select
from sqlalchemy.exc import SQLAlchemyError
from sqlalchemy.ext.asyncio import AsyncEngine, async_sessionmaker, create_async_engine

from .users import User

metadata = MetaData()
users = Table(
    "users",
    metadata,
    Column("id", BigInteger, primary_key=True, autoincrement=False),
    Column("name", String(128), nullable=False),
)


class SqlReader:
    def __init__(self, engine: AsyncEngine):
        self.sessions = async_sessionmaker(engine, expire_on_commit=False)

    async def get(self, user_id: int) -> User | None:
        if user_id > 2**63 - 1:
            return None
        try:
            async with self.sessions() as session:
                row = (
                    await session.execute(select(users).where(users.c.id == user_id))
                ).one_or_none()
                return User(row.id, row.name) if row else None
        except SQLAlchemyError as exc:
            raise ConnectionError("User query failed") from exc

    async def check(self) -> None:
        async with asyncio.timeout(2):
            async with self.sessions() as session:
                await session.execute(select(users.c.id).limit(1))


def make_engine() -> AsyncEngine:
    url = os.environ["DATABASE_URL"]
    options: dict[str, object] = {}
    if url.startswith("mysql+asyncmy:") and "MYSQL_PUBLIC_KEY" in os.environ:
        options["server_public_key"] = Path(os.environ["MYSQL_PUBLIC_KEY"]).read_bytes()
    return create_async_engine(
        url, connect_args=options, pool_pre_ping=True, hide_parameters=True
    )


@asynccontextmanager
async def database() -> AsyncIterator[SqlReader]:
    engine = make_engine()
    try:
        reader = SqlReader(engine)
        await reader.check()
        yield reader
    finally:
        await engine.dispose()
