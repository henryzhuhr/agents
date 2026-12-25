"""Command-line entry point."""

from __future__ import annotations

import argparse
import json
import sys
from collections.abc import Sequence
from contextlib import ExitStack


def greeting(name: str) -> str:
    return f"Hello, {name}!"


def emit(name: str, as_json: bool) -> None:
    message = greeting(name)
    print(json.dumps({"message": message}, ensure_ascii=False) if as_json else message)


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Print a greeting.")
    source = parser.add_mutually_exclusive_group()
    source.add_argument("name", nargs="?")
    source.add_argument("--file", help="one name per line, or - for stdin")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args(argv)
    if args.file is None:
        emit("world" if args.name is None else args.name, args.json)
        return 0

    count = 0
    try:
        with ExitStack() as stack:
            if args.file == "-":
                raw = getattr(sys.stdin, "buffer", None)
                lines = (
                    (line.decode("utf-8") for line in raw)
                    if raw is not None
                    else sys.stdin
                )
            else:
                lines = stack.enter_context(open(args.file, encoding="utf-8"))
            for line in lines:
                if name := line.strip():
                    emit(name, args.json)
                    count += 1
    except (OSError, UnicodeError) as exc:
        print(f"processed={count} error={exc}", file=sys.stderr)
        return 1
    print(f"processed={count}", file=sys.stderr)
    return 0
