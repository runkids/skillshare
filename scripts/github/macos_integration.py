"""Select native macOS integration on the PR merge commit, without running Make."""

import re
import subprocess


def git(*args):
    return subprocess.check_output(["git", *args])


TOOL_TARGET = re.compile(rb"help|devc(?:-[-\w]+)?")


def build_inputs(makefile):
    """Ignore only standalone help/devcontainer targets, not globals or build recipes."""
    tool_recipe = False
    for line in makefile.splitlines():
        if not line:
            continue
        if not line.startswith(b"\t"):
            tool_recipe = line.endswith(b":") and TOOL_TARGET.fullmatch(line[:-1])
        if tool_recipe:
            continue
        if line.startswith(b".PHONY:"):
            names = [name for name in line[7:].split() if not TOOL_TARGET.fullmatch(name)]
            if not names:
                continue
            line = b".PHONY: " + b" ".join(names)
        yield line


def needs_macos():
    # Include both sides of renames and deleted platform files.
    diff = ("diff", "--no-renames", "HEAD^1", "HEAD")
    paths = git(*diff, "--name-only", "-z").split(b"\0")
    for path in paths:
        if path in (b".github/workflows/test.yaml", b"go.mod", b"go.sum"):
            return True
        if path.endswith((b".md", b".mdx")):
            continue
        if re.search(rb"darwin|macos|_unix.*\.go$", path, re.I):
            return True

    if b"Makefile" in paths:
        before = git("show", "HEAD^1:Makefile")
        after = git("show", "HEAD:Makefile")
        if list(build_inputs(before)) != list(build_inputs(after)):
            return True

    # Keep unchanged platform guards, but not incidental prose elsewhere in the file.
    patch = git(*diff, "--text", "-U999999", "--", "*.go", "*.yaml", "*.yml", "*.sh")
    for line in patch.splitlines():
        if re.match(rb"^\s+(//\s|#\s)", line) and not line.lstrip().startswith(b"// +build"):
            continue
        if re.search(rb"darwin|macos|/Applications/|Library/Application Support", line, re.I):
            return True
    return False


if __name__ == "__main__":
    # A failed comparison must never emit a skip decision.
    if not needs_macos():
        print("skip=true")
