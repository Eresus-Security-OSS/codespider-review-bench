#!/usr/bin/env python3
"""Compare CodeSpider's offline findings with the labeled fixture expectations."""

import argparse
from collections import Counter
from pathlib import Path
import re
import subprocess
from tempfile import TemporaryDirectory
from time import perf_counter

ROOT = Path(__file__).resolve().parent
FINDING = re.compile(r"^  \[[a-z]+\] (CS-[A-Z]+-\d+) \((.+):\d+\): ", re.MULTILINE)
CASES = {
    "demo/go-api-break": [("CS-API-002", "invoice.go")],
    "demo/settlement-contract-break": [
        ("CS-API-002", "settlement/settlement.go"),
        ("CS-API-003", "settlement/settlement.go"),
        ("CS-API-004", "settlement/settlement.go"),
    ],
    "demo/settlement-compatible": [],
}


def git(*args):
    return subprocess.check_output(["git", "-C", str(ROOT), *args], text=True).strip()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("codespider", type=Path, help="path to the CodeSpider executable")
    parser.add_argument("--remote", default="origin", help="remote containing baseline and case refs")
    args = parser.parse_args()
    executable = args.codespider.resolve(strict=True)
    base = git("rev-parse", "--verify", "--end-of-options", f"{args.remote}/main^{{commit}}")
    matches = unexpected = missed = 0
    for case, expected in CASES.items():
        commit = git("rev-parse", "--verify", "--end-of-options", f"{args.remote}/{case}^{{commit}}")
        with TemporaryDirectory(prefix="codespider-bench-") as directory:
            checkout = Path(directory) / "case"
            git("worktree", "add", "--quiet", "--detach", str(checkout), commit)
            try:
                start = perf_counter()
                output = subprocess.check_output([str(executable), "review-local", "--base", base], cwd=checkout, text=True)
                elapsed = perf_counter() - start
            finally:
                git("worktree", "remove", str(checkout))
        if not re.search(r"^(Static findings: \d+|No eligible regular source files changed;)", output, re.MULTILINE):
            raise SystemExit(f"{case}: unrecognized review-local output")
        actual = Counter(FINDING.findall(output))
        want = Counter(expected)
        false_positive = actual - want
        false_negative = want - actual
        matches += (actual & want).total()
        unexpected += false_positive.total()
        missed += false_negative.total()
        print(f"{case} {commit[:12]} {elapsed * 1000:.0f} ms: {'PASS' if actual == want else 'FAIL'}")
        for label, items in [("unexpected", false_positive), ("missing", false_negative)]:
            for (rule, path), count in sorted(items.items()):
                print(f"  {label}: {rule} {path} (×{count})")
    print(f"labeled matches={matches}, unexpected={unexpected}, missed={missed}")
    return int(bool(unexpected or missed))


if __name__ == "__main__":
    raise SystemExit(main())
