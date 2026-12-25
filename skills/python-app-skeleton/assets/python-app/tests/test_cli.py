from contextlib import redirect_stdout
from io import StringIO
from unittest import TestCase

from python_app.cli import greeting, main


class CliTest(TestCase):
    def test_greeting(self) -> None:
        self.assertEqual(greeting("Ada"), "Hello, Ada!")

    def test_cli_defaults_to_world(self) -> None:
        output = StringIO()
        with redirect_stdout(output):
            self.assertEqual(main([]), 0)
        self.assertEqual(output.getvalue(), "Hello, world!\n")
