# Targeted simplification and validation (#62–#68)

The comparison uses the merged #61 tree (`c2a7831`) and the final code
revision (`cd802de`). Measurements ran on Windows amd64 with Go 1.26.0
and an Intel Core i5-11300H. Tests and benchmarks are excluded from
production line counts. Complexity and clone detection include tests.

| Measure | #61 | Follow-up |
| --- | ---: | ---: |
| Production Go lines | 13,502 | 13,485 |
| TUI production lines in the three affected files | 1,134 | 1,117 |
| Mean cyclomatic complexity | 6.72 | 6.72 |
| Functions above complexity 15 | 83 | 83 |
| Clone groups at threshold 100 | 0 | 0 |
| Exported declarations, including methods | 360 | 360 |
| Go modules | 98 | 98 |
| Windows amd64 executable, bytes | 24,316,416 | 24,313,344 |

## Decisions

- #65 removes one `confinedFile` call per scenario. The first call checks
  the root ancestors and every path component. The discarded second result
  had no independent error handling. The suite assumes stable input during
  a read. Neither path check makes a subsequent read atomic against a
  concurrent filesystem change. The evaluation file stays at 319 lines and
  preserves traversal, missing, empty and symlink errors.
- #64 uses `ResolveManifest` for pattern names and sizes both name maps
  from the entries. The pattern and rule loops retain their different
  resolver types and preserve cancellation, partial results and list
  warnings. External sources still load and validate complete bundles.
- #66 constructs each pattern result once and uses the catalog's source
  identity in Git results. Embedded constructors keep the explicit nil
  interface on errors. Directory errors differ between pattern and rule
  sources, and rules also validate the `rules` subdirectory.
- #67 retains the second destination inspection. A failure in the first
  check reports the cleaned path. A change after a successful existence
  check can cause an inspection failure on the original path or a type
  error before the overwrite conflict. Combining the calls would remove
  that observation. The preflight and platform replacement paths remain
  intact.
- #62 and #63 share cancellation, viewport dispatch, selection bounds,
  search updates and compatible row labels. A new operation needs one
  generation change to invalidate older results. Confirmed writes use
  a context without cancellation, and exit waits for completion. The
  catalog still trims the query and pages five rows at a time. Palette
  search retains spaces. Catalog and home labels keep their distinct
  styling and viewport calculations.

## Equivalence

The [previous comparison](refactoring-follow-up.md#compatibility-checks)
lists the 21 commands and fixture setup. Repeating those commands against
both revisions produced identical exit codes and output streams. The
file trees after export and removal matched byte for byte. Both stdio
servers returned matching initialization and tool schemas. All six
standard read tool responses matched. No differences appeared in schemas,
registry data, canonical installers, logos or module files.

For the TUI comparison, use the same model project string `project` and
version `test` at 60, 80 and 120 columns, height 32, with and without
color. Compare the bytes of `View().Content` for home, next home item,
palette, filtered palette, catalog, filtered catalog, choice, checkbox,
review, return to form, MCP and message screens. All 72 renderings
matched. The CLI tests cover keyboard navigation, paste, resizing,
cancellation, stale results, write confirmation and failure recovery.
The Linux PTY tests cover terminal restoration. Workspace and rule
tests exercise rollback.

## Local checks

The full Windows suite passed with 75.6% statement coverage. The #61
report recorded 74.5%. Build, vet, Staticcheck, deadcode with tests and
`git diff --check` passed. Windows ran with CGO disabled. The Linux CI
job covers race detection and PTY restoration. The CI matrix runs Go
1.26 and 1.27 on Linux, macOS and Windows.

## Performance

Each benchmark used eight alternating runs per revision at 500 ms per
sample. The figures are benchstat medians and confidence intervals.
Both operations use the validated embedded catalogs in a running process.

| Benchmark | #61 | Follow-up |
| --- | ---: | ---: |
| ListPatternNames time | 520.1 µs ± 19% | 186.6 µs ± 11% |
| ListPatternNames bytes | 397.7 KiB | 104.4 KiB |
| ListPatternNames allocations | 1,010 | 525 |
| SearchPatterns time | 204.8 µs ± 5% | 218.8 µs ± 11% |
| SearchPatterns bytes | 130.8 KiB | 130.8 KiB |
| SearchPatterns allocations | 528 | 528 |

Listing names took 64.1% less time and allocated 73.8% fewer bytes.
The first MCP comparison showed a 42% increase while the integration
suite was running alongside the second build. Alternating both binaries
without other test jobs produced no significant time difference
(p=0.328). The number of allocations was identical.

For fresh processes, run each command with stdout and stderr redirected
from the same empty project. Alternate binary order across 25 pairs,
discard the first pair, and measure elapsed time from process launch to
output capture. Read peak working set with Windows `GetProcessMemoryInfo`.
The table shows median milliseconds with the interquartile range and
median peak working set in KiB. The timing ranges overlap.

| Command | #61, ms | Follow-up, ms | #61, KiB | Follow-up, KiB |
| --- | ---: | ---: | ---: | ---: |
| `version` | 35.87 [34.76–37.15] | 35.03 [33.75–36.24] | 14710 | 14712 |
| `--plain help` | 35.08 [34.05–37.77] | 36.63 [34.75–37.57] | 14702 | 14720 |
| `--plain rules list` | 74.71 [72.85–76.18] | 73.93 [71.74–75.72] | 20726 | 20740 |
| `--plain inspect astro/page@5904` | 67.54 [65.61–70.45] | 67.07 [64.1–68.89] | 20374 | 20410 |
| `--plain doctor` | 39.82 [38.33–42.96] | 40.59 [38.48–41.91] | 14894 | 14904 |
| `--plain verify --json --no-history` | 38.01 [36.77–38.76] | 37.48 [36.03–39.13] | 15120 | 15140 |

## Reproduction

Run these commands in each checkout. For the app benchmark only, copy
`internal/app/operations_benchmark_test.go` from the follow-up to the
baseline checkout first.

```sh
go build -trimpath -o arc.exe ./cmd/arc
go list -m all
gocyclo -avg .
gocyclo -over 15 .
dupl -t 100 .
go test ./... -count=1 -timeout 10m -coverprofile=coverage.out
go tool cover -func=coverage.out
go vet ./...
staticcheck ./...
deadcode -test ./...
go test -race ./... -timeout 20m
```

On PowerShell, quote the entire coverage flag. Count production lines
with `(Get-Content (git ls-files '*.go' | Where-Object { $_ -notlike
'*_test.go' }) | Measure-Object -Line).Lines`. For exports, parse those
files with `go/parser` and count exported names on function, method, type,
constant and variable declarations, excluding fields and local variables.

For the paired runs, compile each package in both checkouts, naming the
binaries with the corresponding prefix (`before` or `after`). Run from
a shared directory with fresh result files. In PowerShell, quote the
complete test flags.

```sh
go test -c -o ../before-app.test.exe ./internal/app
go test -c -o ../before-mcp.test.exe ./internal/mcp
# Repeat in the second checkout with the after prefix.
```

```powershell
foreach ($i in 1..8) {
  $order = if ($i % 2) { @('before','after') } else { @('after','before') }
  foreach ($name in $order) {
    foreach ($pkg in @('app','mcp')) {
      & "./$name-$pkg.test.exe" '-test.run=^$' '-test.bench=BenchmarkListPatternNames|BenchmarkSearchPatterns' '-test.benchmem' '-test.benchtime=500ms' |
        Add-Content -Encoding utf8NoBOM "paired-$name.txt"
    }
  }
}
benchstat paired-before.txt paired-after.txt
```
