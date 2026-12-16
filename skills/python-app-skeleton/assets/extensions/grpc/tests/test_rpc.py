import unittest

import grpc
from python_service import user_pb2, user_pb2_grpc
from python_service.rpc import create_server
from python_service.users import MemoryReader


class RpcTest(unittest.IsolatedAsyncioTestCase):
    async def test_profile(self):
        server = create_server(MemoryReader())
        port = server.add_insecure_port("127.0.0.1:0")
        await server.start()
        self.addAsyncCleanup(server.stop, 0)
        async with grpc.aio.insecure_channel(f"127.0.0.1:{port}") as channel:
            call = user_pb2_grpc.UserServiceStub(channel).GetProfile
            user = await call(user_pb2.GetProfileRequest(id=1), timeout=2)
            self.assertEqual(user.name, "Alice")
            for uid, code in [
                (0, grpc.StatusCode.INVALID_ARGUMENT),
                (2, grpc.StatusCode.NOT_FOUND),
            ]:
                with self.assertRaises(grpc.aio.AioRpcError) as caught:
                    await call(user_pb2.GetProfileRequest(id=uid), timeout=2)
                self.assertEqual(caught.exception.code(), code)
