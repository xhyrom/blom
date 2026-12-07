#!/usr/bin/env python3
"""Regression tests for the documentation sample checker."""

from __future__ import annotations

import multiprocessing
import os
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parent))

import check_samples

ROOT = check_samples.ROOT
BLOM = ROOT / "toolchain/bin/blom"
ENV = {**os.environ, "BLOM_STD": str(ROOT / "std")}
DOCUMENT = ROOT / "www/src/content/docs/test-samples.md"


def check_in_child(sample, result_queue):
    result_queue.put(check_samples.check(sample, BLOM, ENV))


class SamplesCheckTest(unittest.TestCase):
    def check(self, code: str, expected_exit: int):
        sample = check_samples.Sample(DOCUMENT, 1, expected_exit, expected_exit == 1, code)
        return check_samples.check(sample, BLOM, ENV)

    def test_fails_requires_a_compiler_error(self):
        passed, message = self.check(
            "import std/process;\n"
            "fun @public main() {\n"
            "    process::exit(1);\n"
            "}\n",
            expected_exit=1,
        )
        self.assertFalse(passed, message)
        self.assertIn("compiled successfully", message)

    def test_input_reading_sample_does_not_wait_for_interactive_stdin(self):
        sample = check_samples.Sample(
            DOCUMENT,
            1,
            0,
            False,
            "import std/io;\n"
            "fun @public main() -> i32 {\n"
            "    var number: i64 = 0;\n"
            "    if io::read_i64(&number) {\n"
            "        return 99;\n"
            "    }\n"
            "    return 0;\n"
            "}\n",
        )
        results = multiprocessing.Queue()
        process = multiprocessing.Process(target=check_in_child, args=(sample, results))
        process.start()
        process.join(timeout=5)

        self.assertFalse(process.is_alive(), "sample waited for inherited interactive stdin")
        if process.is_alive():
            process.terminate()
            process.join()
        passed, message = results.get(timeout=1)
        self.assertTrue(passed, message)


if __name__ == "__main__":
    unittest.main()
