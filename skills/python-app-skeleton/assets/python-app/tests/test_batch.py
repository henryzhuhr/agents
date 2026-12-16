import json
import sys
from contextlib import redirect_stderr, redirect_stdout
from io import StringIO
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

from python_app.cli import main


class BatchTest(TestCase):
    def test_streams(self):
        out, err = StringIO(), StringIO()
        with (
            patch.object(sys, "stdin", StringIO("Ada\n\n李\n")),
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
