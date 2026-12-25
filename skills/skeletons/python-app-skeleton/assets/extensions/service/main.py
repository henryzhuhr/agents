import argparse
from pathlib import Path

import uvicorn

from .app import create_app
from .config import load
from .logs import configure


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument(
        "--config", type=Path, default=Path("configs/config.example.toml")
    )
    args = parser.parse_args()
    try:
        settings = load(args.config)
    except (OSError, ValueError):
        parser.error("Cannot load configuration. Check TOML fields and USER_API_PORT.")
    configure(settings.log.level, settings.log.format)
    uvicorn.run(
        create_app(timeout=settings.http.timeout),
        host=settings.http.host,
        port=settings.http.port,
        log_config=None,
        access_log=False,
        timeout_graceful_shutdown=15,
    )
