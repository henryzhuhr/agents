import os
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch

from python_service.config import load


class SettingsTest(unittest.TestCase):
    def test_config(self):
        with TemporaryDirectory() as directory, patch.dict(os.environ, clear=True):
            path = Path(directory) / "settings.toml"
            path.write_text('[http]\nhost="localhost"\nport=1234\n')
            self.assertEqual(load(path).http.port, 1234)
            os.environ["USER_API_PORT"] = "2345"
            self.assertEqual(load(path).http.port, 2345)
            os.environ["USER_API_PORT"] = "99999"
            with self.assertRaises(ValueError):
                load(path)
            del os.environ["USER_API_PORT"]
            path.write_text('[http]\nhost="localhost"\nport=1234\nextra=true')
            with self.assertRaises(ValueError):
                load(path)
