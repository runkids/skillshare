import os
from pathlib import Path
import subprocess
import tempfile
import unittest

from macos_integration import git, needs_macos


class MacOSIntegrationTest(unittest.TestCase):
    def setUp(self):
        repo = tempfile.TemporaryDirectory()
        self.addCleanup(repo.cleanup)
        self.addCleanup(os.chdir, os.getcwd())
        os.chdir(repo.name)
        git("init", "-q")
        git("config", "user.name", "CI")
        git("config", "user.email", "ci@example.invalid")

    def commit(self, files):
        for name, content in files.items():
            path = Path(name)
            path.parent.mkdir(parents=True, exist_ok=True)
            if content is None:
                path.unlink()
            else:
                path.write_text(content)
        git("add", "-A")
        git("commit", "-qm", "fixture", "--allow-empty")

    def test_devcontainer_command_and_build(self):
        base = ".PHONY: help build\nhelp:\n\t@echo build\nBINARY ?= bin/tool\nbuild:\n\tgo build\n"
        self.commit({"Makefile": base})
        updated = base.replace("help build", "help build devc-disk").replace(
            "@echo build", "@echo build\n\t@echo devc-disk"
        ) + "\ndevc-disk:\n\t./scripts/devc.sh disk\n"
        self.commit({"Makefile": updated, "docs/macOS.md": "notes"})
        self.assertFalse(needs_macos())
        updated = updated.replace("build devc-disk", "build\n.PHONY: devc-disk")
        self.commit({"Makefile": updated})
        self.assertFalse(needs_macos())
        updated = updated.replace("go build", "go build -race")
        self.commit({"Makefile": updated})
        self.assertTrue(needs_macos())
        self.commit({"Makefile": updated.replace("bin/tool", "bin/new")})
        self.assertTrue(needs_macos())

    def test_comment_and_guard(self):
        code = "// fallback on macOS\npackage p\nconst x = 1\n"
        self.commit({"shared.go": code})
        self.commit({"shared.go": code.replace("1", "2")})
        self.assertFalse(needs_macos())
        guarded = code + 'var native = runtime.GOOS == "darwin"\n'
        self.commit({"shared.go": guarded})
        self.assertTrue(needs_macos())
        self.commit({"shared.go": guarded.replace("1", "3")})
        self.assertTrue(needs_macos())

    def test_platform_changes_and_removals(self):
        self.commit({})
        result = subprocess.run(
            ["python3", str(Path(__file__).with_name("macos_integration.py"))],
            capture_output=True,
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertNotIn(b"skip=true", result.stdout)
        for name in ("go.sum", "go.mod", ".github/workflows/test.yaml",
                     "two words_unix_test.go", "file_darwin.go", "macOS/setup.sh"):
            with self.subTest(path=name):
                self.commit({name: "data"})
                self.assertTrue(needs_macos())
                self.commit({name: None, "shared.go": "package p"})
                self.assertTrue(needs_macos())
