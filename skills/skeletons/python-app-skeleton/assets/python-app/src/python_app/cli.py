"""Command-line entry point."""

from __future__ import annotations

import argparse
from collections.abc import Sequence


def greeting(name: str) -> str:
    return f"Hello, {name}!"


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Print a greeting.")
    parser.add_argument("name", nargs="?", default="world")
    args = parser.parse_args(argv)
    print(greeting(args.name))
    return 0
