import asyncio
import unittest
from contextlib import AsyncExitStack
from unittest.mock import AsyncMock

import httpx
from python_service.app import create_app


class ApiTest(unittest.IsolatedAsyncioTestCase):
    async def client(self, **options):
        app = create_app(**options)
        stack = AsyncExitStack()
        self.addAsyncCleanup(stack.aclose)
        await stack.enter_async_context(app.router.lifespan_context(app))
        return await stack.enter_async_context(
            httpx.AsyncClient(
                transport=httpx.ASGITransport(app=app), base_url="http://test"
            )
        )

    async def test_routes(self):
        client = await self.client()
        for route in ("livez", "healthz", "readyz", "startupz"):
            self.assertEqual((await client.get("/" + route)).status_code, 200)
        for path, status in [("1", 200), ("2", 404), ("0", 400), ("abc", 422)]:
            response = await client.get("/api/v1/users/" + path)
            self.assertEqual(response.status_code, status)
            self.assertTrue(response.headers["X-Request-ID"])

    async def test_concurrent_requests(self):
        client = await self.client()
        responses = await asyncio.gather(
            *(
                client.get("/api/v1/users/1", headers={"X-Request-ID": key})
                for key in ["a", "b"]
            )
        )
        self.assertEqual([r.headers["X-Request-ID"] for r in responses], ["a", "b"])
        self.assertEqual(responses[0].json(), {"id": 1, "name": "Alice"})

    async def test_failures(self):
        reader = AsyncMock()
        client = await self.client(reader=reader, timeout=0.01)
        reader.get.side_effect = RuntimeError("private")
        with self.assertLogs(level="ERROR"):
            response = await client.get("/api/v1/users/1")
        self.assertEqual(response.status_code, 500)
        self.assertNotIn("private", response.text)
        reader.get.side_effect = asyncio.sleep
        self.assertEqual((await client.get("/api/v1/users/1")).status_code, 503)
