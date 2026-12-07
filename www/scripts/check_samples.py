#!/usr/bin/env python3
"""Compile and run every complete Blom code block in the documentation."""

from __future__ import annotations

import argparse
import concurrent.futures
import os
from pathlib import Path
import re
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
DOCS = ROOT / "www/src/content/docs"
FENCE = re.compile(r"^```blom([^\n]*)\n(.*?)^```\s*$", re.MULTILINE | re.DOTALL)


def samples():
    for document in sorted(DOCS.rglob("*")):
        if document.suffix not in (".md", ".mdx"):
            continue
        for number, match in enumerate(FENCE.finditer(document.read_text()), 1):
            flags = match.group(1).strip().split()
            if "nocheck" in flags:
                continue
            expected_exit = 1 if "fails" in flags else 0
            for flag in flags:
                if flag.startswith("exit="):
                    expected_exit = int(flag.removeprefix("exit="))
            yield document, number, expected_exit, match.group(2)


def check(sample, blom: Path, env: dict[str, str]) -> tuple[bool, str]:
    document, number, expected_exit, code = sample
    name = f"{document.relative_to(ROOT)} block {number}"

    with tempfile.TemporaryDirectory(prefix="blom-docs-") as directory:
        source = Path(directory) / "sample.blom"
        source.write_text(code)
        try:
            result = subprocess.run(
                [blom, "run", source],
                capture_output=True,
                text=True,
                timeout=30,
                env=env,
                cwd=ROOT,
            )
        except subprocess.TimeoutExpired:
            return False, f"TIMEOUT {name} (30s)"

    if result.returncode == expected_exit:
        return True, f"PASS {name} (exit {expected_exit})"

    return False, (
        f"FAIL {name}: expected exit {expected_exit}, got {result.returncode}\n"
        f"{result.stdout}{result.stderr}"
    )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--blom", type=Path, default=ROOT / "toolchain/bin/blom")
    args = parser.parse_args()

    blom = args.blom.resolve()
    if not blom.is_file():
        parser.error(f"compiler not found: {blom}; run `moon run toolchain:build` first")

    all_samples = list(samples())
    env = {**os.environ, "BLOM_STD": str(ROOT / "std")}
    failures = 0
    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
        for passed, message in pool.map(lambda sample: check(sample, blom, env), all_samples):
            if not passed:
                print(message)
                failures += 1

    print(f"{len(all_samples) - failures}/{len(all_samples)} documentation samples passed")
    return 1 if failures else 0


if __name__ == "__main__":
    raise SystemExit(main())
