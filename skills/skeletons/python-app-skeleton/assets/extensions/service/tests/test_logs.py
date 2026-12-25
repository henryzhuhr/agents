import json
import logging
import unittest

from python_service.logs import Formatter


class LogTest(unittest.TestCase):
    def test_redaction(self):
        record = logging.makeLogRecord({"msg": "failed Authorization: Bearer private"})
        for style in ("text", "json"):
            result = Formatter(style).format(record)
            self.assertNotIn("private", result)
            self.assertIn("[redacted]", result)
            if style == "json":
                self.assertEqual(json.loads(result)["request_id"], "-")
