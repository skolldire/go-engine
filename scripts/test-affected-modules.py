import importlib.util
import unittest
from pathlib import Path
from unittest.mock import patch


spec = importlib.util.spec_from_file_location("affected_modules", Path(__file__).with_name("affected-modules.py"))
selector = importlib.util.module_from_spec(spec)
spec.loader.exec_module(selector)


class AffectedModulesTest(unittest.TestCase):
    def test_catalog_version_bump(self):
        old = "base\texample.com/base\ttool\tindependent\tv0.1.0\tproduction\tstdlib\t-\n"
        new = old.replace("v0.1.0", "v0.1.1")
        with patch.object(selector, "command", return_value=old), patch.object(Path, "read_text", return_value=new):
            self.assertEqual(selector.catalog_bumps("base"), {Path("base")})

    def test_catalog_structure_change(self):
        old = "base\texample.com/base\ttool\tindependent\tv0.1.0\tproduction\tstdlib\t-\n"
        with patch.object(selector, "command", return_value=old), patch.object(Path, "read_text", return_value=old.replace("stdlib", "other")):
            with self.assertRaises(ValueError):
                selector.catalog_bumps("base")

    def test_workspace_checksum_reaches_transitive_consumer(self):
        graph = "example.com/app example.com/middle@v1.0.0\nexample.com/middle@v1.0.0 example.com/leaf@v1.0.0\n"
        checksum = "example.com/leaf v1.0.0/go.mod h1:checksum\n"
        with patch.object(selector, "command", side_effect=["", graph]), patch.object(Path, "read_text", return_value=checksum):
            self.assertEqual(selector.checksum_consumers("base", {"example.com/app": Path("app")}), {Path("app")})

    def test_workspace_checksum_unknown_consumer(self):
        checksum = "example.com/unknown v1.0.0 h1:checksum\n"
        with patch.object(selector, "command", side_effect=["", ""]), patch.object(Path, "read_text", return_value=checksum):
            with self.assertRaises(ValueError):
                selector.checksum_consumers("base", {})

    def test_workspace_checksum_replacement_falls_back(self):
        old = "example.com/leaf v1.0.0 h1:original\n"
        with patch.object(selector, "command", return_value=old), patch.object(Path, "read_text", return_value=old.replace("original", "changed")):
            with self.assertRaises(ValueError):
                selector.checksum_consumers("base", {})


if __name__ == "__main__":
    unittest.main()
