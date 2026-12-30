# Refactoring follow-up (#55–#60)

## Complexity and duplication

Measurements use Go 1.26.0 on Windows amd64. The comparison starts at the
#54 tree (`0369715`). The #55 and #56 revisions are `64de1ee` and
`f19de22`. Compare `4f136e8` and `77ec76b` for the manifest lookup. Use `gocyclo -top 15 .`, `gocyclo -over 15 .` and
`gocyclo -avg .` in both trees. These counts include tests.

| Function | Before | After #55 |
| --- | ---: | ---: |
| `skillbundle.CheckEvaluations` | 75 | 32 |
| `update.(*Updater).Run` | 55 | 38 |
| `diagnostics.(*Verification).loadArchitecture` | 55 | 22 |

The average falls from 6.79 to 6.72. Both trees have 83 functions above 15.
The highest score is now 50 in `cli.(*uiModel).Update`. The evaluation gate
retains scenario order and release decisions. Result loading, identity,
response, assertions and evidence each have a separate check. Tests pin the
first error when multiple conditions fail. The updater separates fetching
release metadata and staging verified bytes from locking and promotion.
Diagnostics keep scope validation ahead of rule loading and preserve sorted
rule processing. The [architecture review](architecture-review.md) covers
the terminal model and provider dependencies.

Production line counts use PowerShell `(Get-Content (git ls-files '*.go' |
Where-Object { $_ -notlike '*_test.go' }) | Measure-Object -Line).Lines`.
The #54 tree has 13,408 lines. After #55 there are 13,503 lines, including
named methods and explicit error returns. #56 reduces this to 13,475.
The manifest lookup adds 27 lines for a final total of 13,502.
The #56 changes share normalized path validation, remove
two rule catalog wrappers and parse the export format once before any
registry work. The rule and pattern loaders retain their distinct errors
and file checks. Directory source errors and Git fallback policies differ
between domains, so those paths remain separate.

## Process latency and repeated MCP calls

Windows amd64, Intel i5-11300H, Go 1.26.0. Build both revisions with
`go build -trimpath -o arc.exe ./cmd/arc`. Run each command from the
same empty project directory with redirected output. Alternate binary order
for 21 pairs, discard the first pair and measure from process creation
through output capture. The table reports median milliseconds with the
interquartile range, and median peak working set in KiB from
`GetProcessMemoryInfo`. Each sample starts a new process with warm OS
file caches.

| Command | Before, ms | After, ms | Before, KiB | After, KiB |
| --- | ---: | ---: | ---: | ---: |
| `version` | 29.59 [29.11–30.5] | 29.3 [29.02–31.12] | 14690 | 14660 |
| `--plain help` | 29.36 [28.98–30.22] | 29.58 [28.89–30.57] | 14680 | 14670 |
| `--plain rules list` | 64.58 [63.54–65.72] | 64.86 [64.19–65.26] | 20718 | 20780 |
| `--plain inspect astro/page@5904` | 57.76 [57.31–58.28] | 58.05 [57.67–59.09] | 20376 | 20370 |
| `--plain doctor` | 30.96 [30.71–32.13] | 31.0 [30.76–31.66] | 14876 | 14840 |
| `--plain verify --json --no-history` | 32.03 [31.68–33.74] | 31.75 [31.24–32.54] | 15116 | 15110 |

The executable grew from 24,311,808 to 24,316,416 bytes (+0.019%).
The CLI samples show overlapping ranges. For repeated MCP searches, the
profile attributed 64.8% of allocated bytes to `bytes.Clone`. Search and
manifest inspection now copy only mutable manifest fields for embedded
patterns. Directory and Git sources still validate full bundles. The
benchmarks below measure service calls after catalog initialization.

```sh
go test ./internal/mcp -run '^$' -bench '^BenchmarkSearchPatterns$' -benchtime=500ms -count=6 -benchmem -cpuprofile search.cpu -memprofile search.mem -o search.test > before.txt
go tool pprof -top -cum search.test search.cpu
go tool pprof -top -alloc_space search.test search.mem
# Repeat on the second revision with after.txt.
benchstat before.txt after.txt
```

| SearchPatterns | Before | After |
| --- | ---: | ---: |
| Time per call | 395.0 µs ± 17% | 169.7 µs ± 6% |
| Allocation volume | 419.7 KiB | 130.8 KiB |
| Allocations per call | 1,006 | 528 |

Benchstat reported p=0.002 for all three metrics across six samples.
This measures repeated searches within a process.

## Compatibility checks

Build the pre-refactor `6f1ec5c` and the candidate with the same
`-trimpath` command. Run both in the same temporary project path, resetting
the fixture between runs. Start with `src/pages` and an external
`AGENTS.md`. Compare exit codes and raw output streams for these 21 cases.

```text
<no arguments>
version
--plain help
--bogus
add
doctor --bogus
--plain inspect astro/page@5904
--plain rules list
--plain rules inspect architecture/astro-content-site@1
--plain doctor
--plain verify --json --no-history
verify --file
migrate plan --target missing-target
--plain add astro/page@5904 .
--plain create pages-standard src/pages --from astro/page@5904
--plain resolve src/pages/index.astro
--plain inspect src/pages/index.astro
--plain rules add architecture/astro-content-site@1 --format agents
--plain doctor
--plain verify --json --no-history
--plain remove architecture/astro-content-site@1
```

Compare relative names and bytes after rule export and again after removal.
Use `mcp serve` and `mcp cursor` with the same `--project-root` to compare
`initialize` and `tools/list` over stdio. For the standard server, call
all six read tools with the same pattern ID and project path. All 21
commands, both file trees, both server contracts and all six read
responses matched.

```sh
git diff 6f1ec5c -- schemas registry site/install.sh site/install.ps1 docs/img
go test ./... -count=1 -timeout 10m -coverprofile=coverage.out
go tool cover -func=coverage.out
go vet ./...
staticcheck ./...
deadcode -test ./...
go test -race ./... -count=1 -timeout 20m
```

The full Windows suite passed with 74.5% statement coverage, compared
with 74.4% reported for #54. Vet, Staticcheck and deadcode passed. The
six archives, Cursor ZIP and two checksum manifests matched byte for
byte across two packaging runs using the same timestamp and fixture
version `v9.8.7`. All checksums and five packaged Cursor tests passed.

See [release reproduction](refactoring-results.md#reproduce) for the
packaging and checksum procedure. The Windows machine has CGO disabled.
Race detection requires a supported compiler and the Linux CI job.
