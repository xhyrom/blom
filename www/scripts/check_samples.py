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
from typing import NamedTuple

ROOT = Path(__file__).resolve().parents[2]
DOCS = ROOT / "www/src/content/docs"
FENCE = re.compile(r"^```blom([^\n]*)\n(.*?)^```\s*$", re.MULTILINE | re.DOTALL)


class Sample(NamedTuple):
    document: Path
    number: int
    expected_exit: int
    fail_compile: bool
    code: str

    @property
    def name(self) -> str:
        return f"{self.document.relative_to(ROOT)} block {self.number}"


def samples():
    for document in sorted(DOCS.rglob("*")):
        if document.suffix not in (".md", ".mdx"):
            continue
        for number, match in enumerate(FENCE.finditer(document.read_text(encoding="utf-8")), 1):
            flags = match.group(1).strip().split()
            if "nocheck" in flags:
                continue
            expected_exit = 0
            for flag in flags:
                if flag.startswith("exit="):
                    expected_exit = int(flag.removeprefix("exit="))
            yield Sample(document, number, expected_exit, "fails" in flags, match.group(2))


def run(command, *, env, cwd, timeout=30):
    return subprocess.run(
        command,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        stdin=subprocess.DEVNULL,
        timeout=timeout,
        env=env,
        cwd=cwd,
    )


def check(sample: Sample, blom: Path, env: dict[str, str]) -> tuple[bool, str]:
    with tempfile.TemporaryDirectory(prefix="blom-docs-") as directory:
        work = Path(directory)
        source = work / "sample.blom"
        program = work / "sample"
        source.write_text(sample.code, encoding="utf-8")

        try:
            compilation = run([blom, "build", source, "-o", program], env=env, cwd=ROOT)
        except subprocess.TimeoutExpired:
            return False, f"TIMEOUT compiling {sample.name} (30s)"

        if sample.fail_compile:
            if compilation.returncode != 0:
                return True, f"PASS {sample.name} (compiler rejected it)"
            return False, f"FAIL {sample.name}: compiled successfully; expected a compiler error"

        if compilation.returncode != 0:
            return False, (
                f"FAIL compiling {sample.name}: exit {compilation.returncode}\n"
                f"{compilation.stdout}{compilation.stderr}"
            )

        try:
            result = run([program], env=env, cwd=work)
        except subprocess.TimeoutExpired:
            return False, f"TIMEOUT running {sample.name} (30s)"

    if result.returncode == sample.expected_exit:
        return True, f"PASS {sample.name} (exit {sample.expected_exit})"

    return False, (
        f"FAIL {sample.name}: expected exit {sample.expected_exit}, got {result.returncode}\n"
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
