# Architecture refactor validation (#43–#52)

Baseline: `6f1ec5c` ([baseline report](refactoring-baseline.md)).
Final implementation and CI: `592e8ca`. Measurements use Go 1.27.5 on
Windows amd64 unless marked otherwise.

## Compatibility checks

| Surface | Evidence |
| --- | --- |
| CLI | Compared exit codes and exact stdout/stderr on 21 invocations against the baseline binary. Cases covered the redirected welcome screen, version/help, argument errors, registry and rule inspection and listing, installation/creation/resolution, rule export/removal, doctor, JSON verification, and invalid verification/migration requests. |
| TUI | The existing model and presentation tests cover navigation, forms, viewport bounds, cancellation, stale responses and review before writes. The interactive terminal lifecycle also has a Linux-only PTY test; the local run was on Windows. |
| MCP | Compared `initialize` and `tools/list` for both stdio servers, including capability and tool schemas, plus all six read-only tool responses for the standard server. Cursor preview, confirmation, and write boundaries are also exercised by the provider and packaged plugin tests. |
| Schemas and files | `schemas/`, `registry/`, and the Go module files are identical to the baseline. Comparing file names and bytes under the same temporary project after add/create/export and again after removal found no differences, including external instructions. Existing workspace and registry tests exercise symlinks, path confinement, rollback, cache fallback, and scope selection. |
| Installation and update | Canonical installers are byte-identical to the baseline, and the portal build serves their generated copies and all three shared logos at the existing URLs. Both installer syntax checks passed. The published Windows installer installed the packaged `arc 9.8.7` from a localhost fixture, recorded the PATH edit in a test file, and refused replacement without `-Force`. Existing update tests exercise version selection, checksum verification, and rollback. |
| Release | Two runs of the packager plus the Cursor packaging script produced identical bytes for six archives, the Cursor plugin ZIP, and both checksum manifests. Verified every checksum and Windows VERSIONINFO for amd64 and arm64; ran the Windows amd64 binary and all five packaged plugin tests. Linux, macOS, and Windows arm64 were cross-built; native execution on those targets remains covered by the respective CI jobs where available. |

The portal also built twice with identical output, matched all 71 generated
files from the pre-deduplication build, and passed its static route and content
checks. The production-only npm audit reported no findings. The
full npm audit flagged the pre-existing pinned Vite development dependency;
the portal lockfile did not change in this refactor.

## Before and after

| Metric | Baseline | Final |
| --- | ---: | ---: |
| Production Go files / lines | 84 / 13,201 | 92 / 13,408 |
| Test Go files / lines | 40 / 8,545 | 49 / 9,066 |
| Statement coverage | 74.1% | 74.4% |
| Duplicate clone groups (`dupl -t 100 .`) | 0 | 0 |
| Functions / mean cyclomatic complexity | 848 / 6.94 | 888 / 6.79 |
| Maximum complexity | 75 | 75 |
| Functions over complexity 10 / 15 | 152 / 82 | 154 / 83 |
| Go modules | 98 | 98 |
| Windows amd64 `-trimpath` executable | 25,181,184 bytes | 25,216,000 bytes (+0.14%) |
| Linux amd64 `-trimpath` executable | 24,603,827 bytes | 24,644,638 bytes (+0.17%) |
| macOS arm64 `-trimpath` executable | 23,517,170 bytes | 23,555,922 bytes (+0.16%) |

The function count includes tests and benchmarks. The worst function is
`skillbundle.CheckEvaluations` in both snapshots. The improvement in mean
complexity does not imply a reduction in the most complex functions.
Staticcheck and `deadcode -test ./...` reported no findings.
Go 1.26.0 also built the CLI and passed the app, contracts, registry, rules,
MCP, and CLI package tests.
The full coverage run passed with a ten-minute timeout (311 s in
`internal/e2e`); the first run reached the five-minute limit while other
validation jobs were active. The new tests exercise the shared typed
operations and verify that cloned nested metadata can be edited independently.

The first Windows race run hit the 12-minute limit in the end-to-end suite.
Both Spring Boot scenarios, the remaining cases when it timed out, passed
under race detection in a focused rerun. The CLI race test also reproduced
its existing stdio subprocess timeout on the baseline; increasing the test's
shutdown allowance resolved it. A fresh race run of all packages other than
`internal/e2e` passed. There were no race reports; a single full Windows race
run did not finish within the original limit.

### Performance recheck

The [#49 profile](refactoring-performance.md) shows where the catalog savings
come from. A second run alternated baseline and final test executables for six
trials at 400 ms. In-process `rules list` improved from 58.31 to 14.65 ms/op
and 20.11 MiB to 62 KiB/op, MCP search from 33.86 to 0.71 ms/op and
15.43 MiB to 420 KiB/op, and diagnostics verification from 80.44 to
25.04 ms/op and 24.89 to 1.27 MiB/op.

Cobra version dispatch, TUI view time, manifest validation, cold catalog
loading, and warm Git-cache listing showed no statistically significant
timing difference in that run. The TUI allocated about 1% more bytes with
the same allocation count. An apparent workspace timing slowdown did not
repeat when run on its own (2.149 vs 2.157 ms/op, eight paired trials).
The embedded caches keep parsed data for the lifetime of a process; they are
most useful when the same process serves multiple requests.

For the compiled CLI, a same-session retest alternated binaries with the
original baseline (10 runs each for version/help/list, five for doctor/verify).
The historical startup figures were collected on a different run; compare the
paired means below to reduce the effect of system load.

| Command | Baseline mean / peak working set | Final mean / peak working set |
| --- | ---: | ---: |
| `version` | 37.39 ms / 14,781 KiB | 37.34 ms / 14,759 KiB |
| `--plain help` | 37.11 ms / 14,734 KiB | 38.06 ms / 14,793 KiB |
| `--plain doctor` (empty root) | 39.03 ms / 14,876 KiB | 40.45 ms / 14,937 KiB |
| `--plain verify --json --no-history` (empty root) | 38.98 ms / 15,174 KiB | 38.95 ms / 15,128 KiB |
| `--plain rules list` | 80.43 ms / 20,140 KiB | 83.00 ms / 20,671 KiB |

## Reproduce

```sh
go build ./...
go vet ./...
go test ./... -count=1 -timeout 10m -coverprofile=coverage.out
go tool cover -func=coverage.out
go test -race ./... -count=1 -timeout 20m
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
deadcode -test ./...
gocyclo -avg .
dupl -t 100 .
```

Use the [performance instructions](refactoring-performance.md) for the same
benchmark fixtures on both sides of #49; the original baseline did not ship
benchmarks. For black-box comparison, build `./cmd/arc` at both revisions
with `-trimpath`, run sequentially in the same clean fixture path, and compare
exit status, output streams, and generated file trees byte for byte.
For MCP, compare the JSON-RPC results of `initialize`, `tools/list`, and
`tools/call` over stdio. Compare contract and canonical installer files with
`git diff 6f1ec5c -- schemas registry site/install.sh site/install.ps1 docs/img`.

For release verification, run the following twice using distinct output
directories and the same source and timestamp. `v9.8.7` is a fixture version;
no tag or publication is necessary.

```sh
epoch="$(git show -s --format=%ct HEAD)"
go run ./internal/release/cmd/package -tag v9.8.7 -source-epoch "$epoch" -output dist
python3 .github/scripts/package_cursor.py v9.8.7 dist
(cd dist && sha256sum --check arc_v9.8.7_SHA256SUMS.txt)
(cd dist && sha256sum --check archbase-agent_v9.8.7_cursor.zip.sha256)
ARCHBASE_TEST_TAG=v9.8.7 ARCHBASE_TEST_RELEASE="$PWD/dist" \
  node --test plugins/archbase-agent/test/*.test.mjs
```
