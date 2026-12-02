# CodeSpider review benchmark

Labeled Go pull requests for testing API-compatibility findings. These fixtures
model merchant settlement and invoice contracts without external services.

| Case branch | Ground truth |
| --- | --- |
| `demo/go-api-break` | An unchanged consumer no longer compiles after an exported signature changes. |
| `demo/settlement-contract-break` | The package builds, but receipt JSON changes, cancellation and validation errors disappear, and the adapter interface expands. |
| `demo/settlement-compatible` | Payment normalization moves into a private helper with the wire format, cancellation and validation behavior intact. No static contract findings expected. |

## Run the benchmark

Clone this repository with its remote branches. Use Git, Python 3.10+, and a
CodeSpider binary with `review-local` support:

```bash
go test ./...
python3 bench.py /absolute/path/to/codespider
```

The first command checks the clean baseline. The second checks each case
against its merge base with `origin/main` in a separate worktree. It compares
counts by rule ID and file path, prints head SHAs and per-run elapsed times,
and exits nonzero for missing or unexpected findings. It does not run tests in
the case branches or contact a model. Time includes Git inspection and
process startup. These deliberately small fixtures are not a general accuracy
or throughput claim.
