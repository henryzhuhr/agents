from __future__ import annotations

import asyncio
import logging
import re
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from time import monotonic
from uuid import uuid4

from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse
from starlette.middleware.base import RequestResponseEndpoint
from starlette.responses import Response

from .logs import request_id, trace_id
from .users import InvalidId, MemoryReader, MissingUser, Reader, User, profile

logger = logging.getLogger(__name__)


def identifier(value: str | None) -> str:
    if value and re.fullmatch(r"[a-zA-Z0-9_.-]{1,64}", value):
        return value
    return uuid4().hex


def error(status: int, message: str) -> JSONResponse:
    return JSONResponse({"detail": message}, status_code=status)


def create_app(reader: Reader | None = None, *, timeout: float = 3) -> FastAPI:
    @asynccontextmanager
    async def lifespan(app: FastAPI) -> AsyncIterator[None]:
        app.state.reader = reader if reader is not None else MemoryReader()
        try:
            yield
        finally:
            app.state.reader = None

    app = FastAPI(lifespan=lifespan)

    @app.middleware("http")
    async def access(request: Request, call_next: RequestResponseEndpoint) -> Response:
        start = monotonic()
        rid = request_id.set(identifier(request.headers.get("X-Request-ID")))
        tid = trace_id.set(identifier(request.headers.get("X-Trace-ID")))
        try:
            try:
                response = await call_next(request)
            except Exception:
                logger.exception("Request failed")
                response = error(500, "Internal server error")
            response.headers["X-Request-ID"] = request_id.get()
            response.headers["X-Trace-ID"] = trace_id.get()
            logger.info(
                "%s %s status=%d elapsed_ms=%.2f",
                request.method,
                getattr(request.scope.get("route"), "path", "-"),
                response.status_code,
                (monotonic() - start) * 1000,
            )
            return response
        finally:
            request_id.reset(rid)
            trace_id.reset(tid)

    @app.exception_handler(RequestValidationError)
    async def validation_error(
        request: Request, exc: RequestValidationError
    ) -> Response:
        return error(422, "Invalid request")

    @app.get("/livez")
    @app.get("/healthz")
    async def live() -> dict[str, str]:
        return {"status": "ok"}

    @app.get("/startupz")
    @app.get("/readyz")
    async def ready() -> Response:
        if getattr(app.state, "reader", None) is None:
            return error(503, "Not ready")
        return JSONResponse({"status": "ok"})

    @app.get("/api/v1/users/{user_id}", response_model=User)
    async def user(user_id: int) -> User | Response:
        try:
            async with asyncio.timeout(timeout):
                return await profile(app.state.reader, user_id)
        except InvalidId:
            return error(400, "Invalid user ID")
        except MissingUser:
            return error(404, "User not found")
        except (TimeoutError, ConnectionError):
            return error(503, "Service unavailable")

    return app
