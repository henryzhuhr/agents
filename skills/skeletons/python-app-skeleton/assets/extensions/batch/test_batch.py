import json
import sys
from contextlib import redirect_stderr, redirect_stdout
from io import BytesIO, StringIO, TextIOWrapper
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

from python_app.cli import main


class BatchTest(TestCase):
    def test_streams(self):
        out, err = StringIO(), StringIO()
        stream = StringIO("Ada\n\n李\n")
        with (
            patch.object(sys, "stdin", stream),
            redirect_stdout(out),
            redirect_stderr(err),
        ):
            self.assertEqual(main(["--file", "-", "--json"]), 0)
        self.assertEqual(
            [json.loads(line)["message"] for line in out.getvalue().splitlines()],
            ["Hello, Ada!", "Hello, 李!"],
        )
        self.assertEqual(err.getvalue(), "processed=2\n")

    def test_missing(self):
        with TemporaryDirectory() as directory, redirect_stderr(StringIO()):
            self.assertEqual(main(["--file", directory + "/absent"]), 1)

    def test_invalid_stdin(self):
        out, err = StringIO(), StringIO()
        stream = TextIOWrapper(BytesIO(b"\xff\n"), errors="surrogateescape")
        with (
            patch.object(sys, "stdin", stream),
            redirect_stdout(out),
            redirect_stderr(err),
        ):
            self.assertEqual(main(["--file", "-", "--json"]), 1)
        self.assertEqual(out.getvalue(), "")
        self.assertIn("processed=0", err.getvalue())
