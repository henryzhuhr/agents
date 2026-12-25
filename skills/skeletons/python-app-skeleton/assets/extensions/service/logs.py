"""Configure once in the executable. Keep request data out of log messages."""

import json
import logging
import re
import traceback
from contextvars import ContextVar

request_id = ContextVar("request_id", default="-")
trace_id = ContextVar("trace_id", default="-")


SENSITIVE = re.compile(
    r"(?i)\b(password|authorization|token|secret|api[_-]?key)\s*[:=].*",
    re.DOTALL,
)


class Formatter(logging.Formatter):
    def __init__(self, style: str):
        super().__init__()
        self.style_name = style

    def format(self, record: logging.LogRecord) -> str:
        fields: dict[str, object] = {
            "time": self.formatTime(record),
            "level": record.levelname,
            "logger": record.name,
            "message": SENSITIVE.sub(r"\1=[redacted]", record.getMessage()),
            "request_id": request_id.get(),
            "trace_id": trace_id.get(),
        }
        if record.exc_info:
            # Avoid serializing exception messages, source lines or local variables.
            fields["stack"] = [
                f"{frame.name}:{frame.lineno}"
                for frame in traceback.extract_tb(record.exc_info[2])
            ]
        if self.style_name == "text":
            return " ".join(f"{key}={value!r}" for key, value in fields.items())
        return json.dumps(fields, ensure_ascii=False)


def configure(level: str, style: str) -> None:
    handler = logging.StreamHandler()
    handler.setFormatter(Formatter(style))
    logging.basicConfig(level=level, handlers=[handler], force=True)
