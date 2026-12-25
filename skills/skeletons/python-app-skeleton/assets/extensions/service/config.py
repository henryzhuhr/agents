import os
import tomllib
from pathlib import Path
from typing import Literal

from pydantic import BaseModel, ConfigDict, Field


class Section(BaseModel):
    model_config = ConfigDict(extra="forbid", strict=True, frozen=True)


class Http(Section):
    host: str = Field(min_length=1, pattern=r"^\S+$")
    port: int = Field(ge=1, le=65535)
    timeout: float = Field(default=3, gt=0, allow_inf_nan=False)


class Log(Section):
    level: Literal["DEBUG", "INFO", "WARNING", "ERROR"] = "INFO"
    format: Literal["text", "json"] = "json"


class Settings(Section):
    http: Http
    log: Log = Log()


def load(path: Path) -> Settings:
    with path.open("rb") as stream:
        data = tomllib.load(stream)
    if "USER_API_PORT" in os.environ:
        http = data.setdefault("http", {})
        if not isinstance(http, dict):
            raise ValueError("Invalid HTTP section")
        http["port"] = int(os.environ["USER_API_PORT"])
    return Settings.model_validate(data)
