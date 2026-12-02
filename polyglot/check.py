#!/usr/bin/env python3
"""Run the independent behavior oracle for each polyglot fixture."""

import argparse
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent
LANGUAGES = ('rust', 'php', 'go', 'python', 'typescript', 'javascript')


def check(language, scratch):
    cwd = ROOT / language
    if language == 'rust':
        executable = scratch / 'ledger-test'
        subprocess.run(['rustc', '--edition=2021', '--test', 'ledger.rs', '-o', str(executable)], check=True, cwd=cwd)
        args, marker = [str(executable)], 'retries_are_idempotent_within_a_tenant_only'
    elif language == 'php':
        args, marker = ['php', 'refund_test.php'], 'Refund 2 expected'
    elif language == 'go':
        args, marker = ['go', 'test', '-count=1', '.'], 'rejected transfer mutated accounts'
    elif language == 'python':
        args, marker = ['python3', '-B', '-m', 'unittest', 'test_pagination'], 'AssertionError:'
    elif language == 'typescript':
        subprocess.run(['tsc', '--strict', '--target', 'ES2020', '--module', 'commonjs', '--outDir', str(scratch), 'version_test.ts'], check=True, cwd=cwd)
        args, marker = ['node', str(scratch / 'version_test.js')], 'Error: adjacent bigint version lost'
    else:
        args, marker = ['node', '--test', 'batch.test.mjs'], 'Expected values to be strictly deep-equal'
    result = subprocess.run(args, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    return result, marker


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--expect-regressions', action='store_true', help='require the labeled behavior errors on the regression branch')
    parser.add_argument('languages', nargs='*', metavar='LANGUAGE')
    args = parser.parse_args()
    languages = args.languages or LANGUAGES
    if unknown := sorted(set(languages) - set(LANGUAGES)):
        parser.error(f'unknown language(s): {", ".join(unknown)}')
    all_ok = True
    with tempfile.TemporaryDirectory(prefix='codespider-polyglot-') as tmp:
        for language in languages:
            try:
                result, marker = check(language, Path(tmp))
                ok = (result.returncode != 0 and marker in result.stdout) if args.expect_regressions else result.returncode == 0
                print(f'{language}: {"pass" if ok and not args.expect_regressions else "expected regression" if ok else "unexpected result"}')
                if not ok:
                    print(result.stdout, end='')
            except (OSError, subprocess.CalledProcessError) as error:
                ok = False
                print(f'{language}: cannot build or run oracle: {error}')
            all_ok &= ok
    return int(not all_ok)


if __name__ == '__main__':
    raise SystemExit(main())
