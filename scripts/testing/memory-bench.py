"""Measure fresh CLI processes against a disposable, synthetic Markdown library."""

import argparse
import json
import os
from pathlib import Path
import statistics
import subprocess
import tempfile
import time


def fixture(home):
    config = home / ".config/skillshare"
    root = config / "extras/memory"
    root.mkdir(parents=True)
    (config / "config.yaml").write_text(
        f"source: {config}/skills\ntargets: {{}}\nextras:\n  - name: memory\n    targets: []\n",
        encoding="utf-8",
    )
    with (root / "INDEX.md").open("w", encoding="utf-8") as index:
        index.write("# Notes\n\n")
        for i in range(10000):
            name = f"note-{i:05d}.md"
            index.write(f"- [Note {i}]({name})\n")
            body = f"# Note {i}\n\n> Keywords: build, topic{i}\n\n"
            body += "Check the project status. 測試筆記。\n" * 20
            if i % 100 == 0:
                body += "\n## Release\n\nPublish the release.\n"
            (root / name).write_text(body, encoding="utf-8")
    return root


def measure(binary, home, args):
    env = dict(HOME=str(home), PATH=os.environ["PATH"], XDG_CACHE_HOME=str(home / ".cache"))
    times = []
    for _ in range(8):
        start = time.perf_counter()
        raw = subprocess.check_output(
            [binary, "extras", "memory", *args, "-g", "--json"], env=env, cwd=home
        )
        times.append((time.perf_counter() - start) * 1000)
        result = json.loads(raw)
    print(binary.name, *args, f"{statistics.median(times[1:]):.1f} ms, {len(raw)} bytes")
    return result


def sqlite_reference(home, files):
    """A path-only reference. No passage parsing or lifecycle checks."""
    import sqlite3

    db = home / "reference.db"
    conn = sqlite3.connect(db)
    try:
        conn.execute("CREATE TABLE notes(path TEXT PRIMARY KEY, body TEXT)")
        conn.executemany("INSERT INTO notes VALUES (?, ?)",
                         ((p.name, p.read_text(encoding="utf-8")) for p in files))
        conn.execute("CREATE VIRTUAL TABLE idx USING fts5(body, content='notes', content_rowid='rowid')")
        conn.execute("INSERT INTO idx(idx) VALUES ('rebuild')")
        conn.commit()
        print("SQLite", sqlite3.sqlite_version, "including FTS5, bytes:", db.stat().st_size)
        query = ("SELECT path FROM idx JOIN notes ON notes.rowid = idx.rowid "
                 "WHERE idx MATCH 'release' ORDER BY rank LIMIT 20")
        times = []
        for _ in range(101):
            start = time.perf_counter()
            rows = conn.execute(query).fetchall()
            times.append((time.perf_counter() - start) * 1000)
            if len(rows) != 20:
                raise SystemExit("Unexpected FTS5 results")
        print(f"FTS5, paths only: {statistics.median(times[1:]):.3f} ms")
    finally:
        conn.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    parser.add_argument("--baseline", type=Path)
    parser.add_argument("--sqlite", action="store_true", help="also measure a path-only SQLite FTS5 query")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as tmp:
        home = Path(tmp)
        root = fixture(home)
        files = sorted(root.glob("*.md"))
        print("Markdown bytes:", sum(p.stat().st_size for p in files))
        if hasattr(files[0].stat(), "st_blocks"):
            print("Markdown allocated bytes:", sum(p.stat().st_blocks * 512 for p in files))
        recall = ["recall", "release", "--limit", "20"]
        brief = ["brief", "--query", "release", "--budget", "2000"]
        if args.baseline:
            before = measure(args.baseline.resolve(), home, recall)
        after = measure(args.binary.resolve(), home, recall)
        if len(after["hits"]) != 20 or (args.baseline and before != after):
            raise SystemExit("Unexpected search results")
        measure(args.binary.resolve(), home, brief)
        compact = measure(args.binary.resolve(), home, brief + ["--related", "--compact"])
        if compact["used"] > 2000 or len(compact["sections"]) != 5:
            raise SystemExit("Unexpected compact brief")
        if args.sqlite:
            sqlite_reference(home, files)


if __name__ == "__main__":
    main()
