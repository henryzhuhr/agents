"""执行者只接收 task。评审者另查 expect、exclude 和 verify。"""

from dataclasses import dataclass, field
from typing import Union


@dataclass(frozen=True)
class Link:
    target: str


@dataclass(frozen=True)
class Step:
    task: str
    expect: str
    exclude: str
    verify: str
    allowed: tuple[str, ...] = ()
    mode: str = "explicit"


@dataclass(frozen=True)
class Scenario:
    title: str
    files: dict[str, Union[str, Link]]
    steps: tuple[Step, ...]
    extras: dict[str, Union[str, Link]] = field(default_factory=dict)
