from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol


@dataclass(frozen=True)
class User:
    id: int
    name: str


class Reader(Protocol):
    async def get(self, user_id: int) -> User | None: ...


class MemoryReader:
    async def get(self, user_id: int) -> User | None:
        return User(1, "Alice") if user_id == 1 else None


class InvalidId(Exception):
    pass


class MissingUser(Exception):
    pass


async def profile(reader: Reader, user_id: int) -> User:
    if user_id <= 0:
        raise InvalidId
    user = await reader.get(user_id)
    if user is None:
        raise MissingUser
    return user
