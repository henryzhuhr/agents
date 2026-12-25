import asyncio
import unittest
from unittest.mock import patch

from python_worker.worker import execute


class WorkerTests(unittest.IsolatedAsyncioTestCase):
    async def test_timeout_cancels_task(self):
        with patch("python_worker.worker.run_task", return_value=None) as task:
            task.side_effect = asyncio.Event().wait
            with self.assertLogs(level="ERROR"):
                self.assertFalse(await execute(0.01, 0, asyncio.Event()))
            task.assert_awaited_once()

    async def test_retry(self):
        with patch("python_worker.worker.run_task") as task:
            task.side_effect = [ConnectionError(), None]
            with self.assertLogs(level="ERROR"):
                self.assertTrue(await execute(1, 1, asyncio.Event()))
            self.assertEqual(task.await_count, 2)

    async def test_shutdown_cancels_backoff(self):
        stop = asyncio.Event()
        stop.set()
        with patch("python_worker.worker.run_task", side_effect=TimeoutError) as task:
            with self.assertLogs(level="ERROR"):
                self.assertFalse(await execute(1, 3, stop))
            task.assert_awaited_once()
