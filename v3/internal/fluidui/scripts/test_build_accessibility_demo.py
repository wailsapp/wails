import importlib.util
import os
from pathlib import Path
import plistlib
import subprocess
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("accessibility_bundle", Path(__file__).with_name("build-accessibility-demo.py"))
bundle = importlib.util.module_from_spec(spec)
spec.loader.exec_module(bundle)


class AccessibilityBundleTests(unittest.TestCase):
    def test_build_metadata_and_failed_rebuild_preserves_app(self):
        with tempfile.TemporaryDirectory() as temporary:
            app = Path(temporary) / "Demo with spaces.app"

            def compile_demo(command, **options):
                self.assertEqual(options["cwd"], bundle.ROOT / "wailsui")
                self.assertEqual(options["env"]["CGO_ENABLED"], "1")
                executable = Path(command[3])
                executable.write_bytes(b"built demo")
                executable.chmod(0o755)

            with patch.object(bundle.subprocess, "run", side_effect=compile_demo):
                self.assertEqual(bundle.build_bundle(app), app)
            binary = app / "Contents/MacOS/accessibility-demo"
            metadata = app / "Contents/Info.plist"
            original = metadata.read_bytes()
            info = plistlib.loads(original)
            self.assertEqual(info["CFBundleExecutable"], binary.name)
            self.assertEqual(info["CFBundleIdentifier"], bundle.BUNDLE_ID)
            self.assertTrue(info["NSHighResolutionCapable"])
            self.assertTrue(os.access(binary, os.X_OK))
            with patch.object(bundle.subprocess, "run", side_effect=subprocess.CalledProcessError(1, "go")):
                with self.assertRaises(subprocess.CalledProcessError):
                    bundle.build_bundle(app)
            self.assertEqual(binary.read_bytes(), b"built demo")
            self.assertEqual(metadata.read_bytes(), original)
            self.assertEqual(list(app.parent.iterdir()), [app])

    def test_refuses_unrelated_app_before_build(self):
        with tempfile.TemporaryDirectory() as temporary:
            app = Path(temporary) / "Other.app"
            (app / "Contents").mkdir(parents=True)
            metadata = app / "Contents/Info.plist"
            metadata.write_bytes(plistlib.dumps({"CFBundleIdentifier": "another.app"}))
            with patch.object(bundle.subprocess, "run") as compiler:
                with self.assertRaisesRegex(ValueError, "different app"):
                    bundle.build_bundle(app)
                compiler.assert_not_called()
            self.assertEqual(plistlib.loads(metadata.read_bytes())["CFBundleIdentifier"], "another.app")


if __name__ == "__main__":
    unittest.main()
