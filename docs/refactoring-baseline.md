# Refactoring baseline (#43–#52)

Snapshot taken before the architecture refactor at commit `6f1ec5c` on branch
`refactor/architecture-43-52` (2026-12-30).

Environment: Windows (`win32`), Go 1.27.5 `windows/amd64` (the module requires
Go 1.26 or newer), Node 26.13.1, Python 3.15.2. The baseline binary was built
with `go build -trimpath ./cmd/arc` (version `dev`).

The refactor must preserve every observable contract: CLI commands, flags,
exit codes, stdout/stderr text, terminal UI behavior, MCP tool names and JSON
schemas, YAML/JSON schemas, generated workspace files, installation, update and
release distribution behavior.

## Reproduce

Run from the repository root with Go 1.26+ on `PATH`. Static analysis tools are
optional local helpers (install them outside the module, for example with
`go install`); none are build or test dependencies.

```bash
# Correctness
go build ./...
go vet ./...
go test ./... -count=1 -timeout 5m

# Coverage
go test ./... -count=1 -timeout 5m -coverprofile=coverage.out
go tool cover -func=coverage.out | tail -n 1

# Static analysis (optional tools)
staticcheck ./...
deadcode ./...
gocyclo -top 10 . ; gocyclo -over 15 .
dupl -t 100 .

# Size, dependencies, builds, reproducibility
go list -m all | wc -l
go build -trimpath -o arc-baseline.exe ./cmd/arc
GOOS=linux GOARCH=amd64 go build -trimpath -o arc-linux-amd64 ./cmd/arc
GOOS=darwin GOARCH=arm64 go build -trimpath -o arc-darwin-arm64 ./cmd/arc

# Assets and installers that must stay byte-identical or generated
sha256sum site/install.sh site/public/install.sh site/install.ps1 site/public/install.ps1 \
  docs/img/* site/public/assets/*
```

On PowerShell, replace `sha256sum` with `Get-FileHash` and use `$LASTEXITCODE`
when checking tool failures. The repository has no benchmark suite at this
baseline; benchmarks are introduced in #49.

Startup latency, CPU and peak working set were measured on the compiled
baseline binary with a `System.Diagnostics.Process` wrapper and
`GetProcessMemoryInfo` (`PeakWorkingSetSize`), averaging 10 runs for `version`
and `--plain help`, and 5 runs for `doctor`/`verify` against an empty temporary
project root.

## Baseline metrics

| Metric | Baseline |
| --- | --- |
| Production Go code | 84 files / 13,201 lines |
| Test Go code | 40 files / 8,545 lines |
| Total Go code | 124 files / 21,746 lines |
| Overall statement coverage | 74.1% |
| Duplicate clone groups (`dupl -t 100 .`) | 0 |
| Functions / average cyclomatic complexity | 848 / 6.94 |
| Maximum cyclomatic complexity | 75 (`skillbundle.CheckEvaluations`) |
| Functions over complexity 10 / 15 | 152 / 82 |
| Modules in `go list -m all` | 98 |
| `windows/amd64` binary (`-trimpath`) | 25,181,184 bytes |
| Local build time | 1.3–3.1 s (warm build cache) |
| Cross build `linux/amd64` | 24,603,827 bytes |
| Cross build `darwin/arm64` | 23,517,170 bytes |
| `arc version` wall time / CPU / peak RSS | 31.0 ms / 31.2 ms / 14,824 KB |
| `arc --plain help` wall time / CPU / peak RSS | 30.4 ms / 31.2 ms / 14,664 KB |
| `arc --plain --project-root <tmp> doctor` (empty root) | 33.5 ms / 15.6 ms / 14,936 KB |
| `arc --plain --project-root <tmp> verify --json --no-history` | 33.4 ms / 31.2 ms / 15,152 KB |
| `go test ./...` | Pass; `internal/e2e` about 209 s, full run about 3.5 min |

Production and test line counts include Go files under `cmd/`, `internal/`,
and the embedded `registry/embed.go` and `schemas/embed.go`. Counts use
`Get-Content <file> | Measure-Object -Line` / `wc -l`; reporting methods may
differ by a few lines from other tools.

### Coverage by package

| Package | Coverage |
| --- | --- |
| `internal/cli` | 70.7% |
| `internal/contracts` | 76.1% |
| `internal/cursor` | 66.1% |
| `internal/diagnostics` | 77.6% |
| `internal/filesystem` | 55.6% |
| `internal/mcp` | 86.7% |
| `internal/patterns` | 85.2% |
| `internal/registry` | 81.2% |
| `internal/release` | 57.7% |
| `internal/rules` | 79.7% |
| `internal/skillbundle` | 79.6% |
| `internal/update` | 88.7% |
| `internal/workspace` | 73.9% |
| Other packages (no statements covered: `cmd/arc`, `e2e`, `install`, `version`) | n/a |

### Highest-complexity functions

`skillbundle.CheckEvaluations` 75, `workspace.(*Service).install` 55,
`update.(*Updater).Run` 55, `diagnostics.(*Verification).loadArchitecture` 55,
`cli.(*uiModel).Update` 50, `diagnostics.TestVerifyDebugDiagnostics` 43,
`cli.(*uiModel).View` 39, `diagnostics.(*Verification).measure` 39,
`rules.Render` 38, `diagnostics.Verify` 38, `skillbundle.RunSuite` 38.

### Static analysis baseline

`staticcheck ./...` reports 15 findings, all considered by #44:

- `internal/cli/cursor.go:17` ST1005
- `internal/cursor/server.go:99,134,192` ST1005 (192 also trailing punctuation)
- `internal/cursor/watch.go:64` SA1019 deprecated MCP logging API
- `internal/diagnostics/verify_result.go:348` S1016
- `internal/release/release.go:357` SA1019 deprecated `SetModTime`
- `internal/rules/central.go:181`, `documents.go:214`, `sources.go:103` ST1005
- `internal/skillbundle/bundle.go:263` SA1019 deprecated `SetModTime`
- `internal/update/validation_test.go:26` SA1019 deprecated `runtime.GOROOT`
- `internal/workspace/workspace.go:22` ST1005

`deadcode ./...` reports 15 unreachable functions outside tests:

- `internal/contracts/loader.go`: `LoadManifest`, `LoadScope`, `LoadRule`,
  `EncodeScope`, `loadFile`
- `internal/filesystem/filesystem.go`: `CopyTree`
- `internal/registry/directory.go`: `NewDirectorySource`
- `internal/release/release.go`: `AssetNames`, `VerifyChecksums`, `equalBytes`
- `internal/rules/export.go`: `Render`, `managedMarkers`
- `internal/rules/exporter.go`: `Exporter.Export`
- `internal/rules/remover.go`: `Exporter.Remove`
- `internal/rules/sources.go`: `NewDirectorySource`

Some of these symbols are referenced only by tests or are compatibility
helpers; #44 must confirm usage across tests, build tags and auxiliary
executables before removing or unexporting them.

## Observable contracts and regression coverage

Exit codes:

- `0` on success, including help output for group commands.
- `1` for general errors, unknown flags and argument validation failures.
- `2` for validation or diagnostic failures in `doctor`, `verify` and
  `migrate plan` (for example `verify --file ""`,
  `verify --history --list`, `doctor --bogus` and unreachable migration
  targets).
- `130` for interrupted `verify`/`migrate` runs (covered by unit tests).

Output streams:

- Command results go to stdout; errors and warnings go to stderr.
- Errors are plain text when output is redirected or `--plain` is passed, and
  decorative status symbols are only used on rich terminals.
- `arc mcp serve` writes protocol traffic to stdio and no normal output.
- The bare command renders the welcome screen with no ANSI when redirected;
  explicit help never includes the welcome screen.

Files and contracts:

- Workspace metadata lives under `.archbase/` (`scopes.yaml`, local
  patterns, exported rule documents) and is project-root confined.
- Rule exports write `.archbase/rules/*` plus native indices: `AGENTS.md`,
  `CLAUDE.md`, `.cursor/rules/archbase.mdc` and
  `.github/copilot-instructions.md`; removal restores external content.
- Public schemas are embedded from `schemas/`; skill delivery contracts live
  under `internal/skillbundle`.
- MCP exposes six tools, scoped to the project root, with reviewed writes.
- Installers are published at the existing `site/install.sh` and
  `site/install.ps1` URLs, duplicated byte-for-byte under `site/public/`.
- Documentation images in `docs/img` are duplicated byte-for-byte in
  `site/public/assets` (`logo.jpg`, `logo_full.jpg`,
  `logo_without_background.png`).

Existing suites cover the primary flows: `internal/e2e/flow_test.go` exercises
add/create/resolve/inspect/rules/remove and MCP across all official stacks;
`internal/cli/*_test.go` covers commands, presentation, welcome, TUI, verify,
doctor and update; `internal/rules`, `internal/workspace`, `internal/registry`,
`internal/contracts`, `internal/mcp`, `internal/diagnostics`,
`internal/cursor`, `internal/skillbundle`, `internal/release`,
`internal/update`, `internal/patterns`, `internal/filesystem` and
`internal/install` cover their package contracts.

## Characterization tests added in #43

`internal/cli/characterization_test.go` pins currently untested observable CLI
behavior:

- exit code `1` and exact stderr for an unknown root flag and missing
  positional arguments;
- exit code `2` and exact stderr for `doctor --bogus`,
  `verify --file ""` and `verify --history --list`;
- exit code `2`, stdout and empty stderr for `migrate plan` with an
  unreachable target.
