"""Local plaintext gRPC example sharing the user use case."""

from __future__ import annotations

import argparse
import asyncio
import logging
import signal
from collections.abc import Awaitable, Callable
from typing import Any

import grpc

from . import user_pb2, user_pb2_grpc
from .users import InvalidId, MemoryReader, MissingUser, Reader, profile

logger = logging.getLogger(__name__)


class AccessLog(grpc.aio.ServerInterceptor):
    async def intercept_service(
        self,
        continuation: Callable[
            [grpc.HandlerCallDetails], Awaitable[grpc.RpcMethodHandler | None]
        ],
        handler_call_details: grpc.HandlerCallDetails,
    ) -> grpc.RpcMethodHandler | None:
        logger.info("RPC %s", handler_call_details.method)
        return await continuation(handler_call_details)


class Users(user_pb2_grpc.UserServiceServicer):
    def __init__(self, reader: Reader) -> None:
        self.reader = reader

    async def GetProfile(
        self,
        request: user_pb2.GetProfileRequest,
        context: grpc.aio.ServicerContext[Any, Any],
    ) -> user_pb2.Profile:
        try:
            async with asyncio.timeout(3):
                user = await profile(self.reader, request.id)
            return user_pb2.Profile(id=user.id, name=user.name)
        except InvalidId:
            await context.abort(grpc.StatusCode.INVALID_ARGUMENT, "Invalid ID")
        except MissingUser:
            await context.abort(grpc.StatusCode.NOT_FOUND, "User not found")
        except TimeoutError:
            await context.abort(grpc.StatusCode.DEADLINE_EXCEEDED, "Query timed out")
        except ConnectionError:
            await context.abort(grpc.StatusCode.UNAVAILABLE, "Unavailable")
        except Exception:
            logger.exception("Profile query failed")
            await context.abort(grpc.StatusCode.INTERNAL, "Internal error")


def create_server(reader: Reader) -> grpc.aio.Server:
    server = grpc.aio.server(interceptors=[AccessLog()])
    user_pb2_grpc.add_UserServiceServicer_to_server(Users(reader), server)
    return server


async def serve(address: str) -> None:
    server = create_server(MemoryReader())
    server.add_insecure_port(address)
    stop = asyncio.Event()
    loop = asyncio.get_running_loop()
    try:
        loop.add_signal_handler(signal.SIGTERM, stop.set)
        loop.add_signal_handler(signal.SIGINT, stop.set)
    except NotImplementedError:
        pass
    await server.start()
    try:
        await stop.wait()
    finally:
        await server.stop(5)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--addr", default="127.0.0.1:19090")
    logging.basicConfig(level=logging.INFO)
    asyncio.run(serve(parser.parse_args().addr))
