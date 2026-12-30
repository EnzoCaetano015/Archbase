# Development and contributions

Building Archbase requires Go 1.26 or newer. Start with
[CONTRIBUTING.md](../CONTRIBUTING.md) and keep Go packages under `internal/`
until a public API is intentionally designed.

## Build and validate

```bash
git clone https://github.com/EnzoCaetano015/Archbase.git
cd Archbase
go test ./...
go vet ./...
go build -trimpath ./cmd/arc
./arc help
```

On Windows, run the binary with `.\arc.exe help`. Source builds report `arc dev` by default. Installation options are documented in the [installation guide](installation.md).

### Checks in CI

The [CI matrix](../.github/workflows/ci.yml) runs tests, vet and a native
build on Linux, macOS, and Windows with Go 1.26 and 1.27. One Linux matrix
entry also checks formatting, runs Staticcheck, and runs the race detector:

```sh
gofmt -l cmd internal registry schemas
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race ./... -timeout 20m
```

Run the formatting check in a checkout with LF line endings. Staticcheck
uses Go 1.27 in CI; the race detector requires cgo and a supported C compiler.
For cross-platform release artifacts, the release packager builds amd64 and
arm64 binaries for all three systems (see below).

## Package map

| Path | Responsibility |
| --- | --- |
| `cmd/arc`, `internal/cli`, `internal/app` | Process entry point, CLI/TUI presentation, and shared typed operations |
| `internal/contracts`, `schemas` | Public document types, validation, and embedded schema files |
| `internal/patterns`, `internal/registry`, `registry` | Pattern bundles, registry sources/cache, and embedded catalog data |
| `internal/workspace`, `internal/filesystem` | Scope selection, installation, storage, and filesystem primitives |
| `internal/rules`, `internal/diagnostics` | Rule catalogs/exports, doctor, verification, and migration planning |
| `internal/mcp`, `internal/providers/cursor` | Read-only MCP tools and the Cursor-specific reviewed-write integration |
| `internal/install`, `internal/update`, `internal/release`, `internal/version` | Installation paths, explicit updates, packaging, and version metadata |
| `internal/skillbundle`, `internal/e2e` | Skill delivery tooling and cross-package flow tests |

## Contribute

See [architecture verification and migration](verify.md) and [configuration diagnostics](doctor.md)
for the runtime interfaces. The public schemas live in `schemas/`. The proposals
under `docs/proposals/` preserve the original design and example contracts.

Skill delivery tooling lives under `internal/skillbundle`, separately from `arc`.
See [Architecture Starter and skill delivery](skills.md) for versioned JSON
contracts, catalog locking, deterministic ZIPs and local evaluation records.

Run the built binary without arguments in a terminal to test the interactive UI. `--plain` keeps the non-interactive presentation. CLI and TUI share typed operations under `internal/app`; rendering must never parse command output or launch another `arc` process. The UI uses the pinned Bubble Tea, Bubbles, and Lip Gloss v2 dependencies.

## Provider integrations

The core (`internal/app`, `internal/workspace`, `internal/registry`, `internal/contracts`, `internal/rules`, `internal/diagnostics`, and `internal/mcp`) stays independent of any editor or agent provider. Provider-specific integrations live under `internal/providers/<name>`; the existing Cursor integration is `internal/providers/cursor`, wired explicitly by `internal/cli/cursor.go`.

To add a provider:

1. Put its implementation in `internal/providers/<name>` and reuse the shared core services instead of importing another provider.
2. Wire its commands or entry points explicitly in `internal/cli` and add release/plugin packaging only when the provider needs it.
3. Keep shared MCP, skillbundle/Tool Index, and core behavior provider-neutral; do not add placeholder providers or empty capability interfaces.

The [Cursor Agent guide](cursor-agent.md) documents the reference integration.
Exercise the provider from its wired entry point, including protocol output
and any confirmation or cancellation paths. For Cursor, start with
`go test ./internal/providers/cursor ./internal/mcp ./internal/cli`.

When changing the terminal UI, check navigation, forms, and scrolling at 60, 80, and 120 columns. Verify terminal restoration after exit and failure on Linux and Windows, along with the existing build matrix. Automated model tests cover state transitions, cancellation, stale results, review-before-write, content preservation, and layout bounds.

Create a branch, make the change, and run the validation commands above. Open a pull request describing the problem, resulting behavior, relevant tests, and documentation changes.

Follow the repository's [contribution rules](../AGENTS.md). In particular:

- Keep public YAML contracts, [schemas](schemas.md), tests, and documentation synchronized.
- Keep registry entries sorted by ID and validate every declared required file.
- Keep patterns focused on code structure and rules focused on architecture.
- Preserve local customization and require explicit opt-in before overwriting existing files.

## Release builds

To inject a version into a local build:

```bash
go build \
  -ldflags "-X github.com/EnzoCaetano015/Archbase/internal/version.Value=0.3.2" \
  ./cmd/arc
```

Official release archives are produced by the [release workflow](../.github/workflows/release.yml). A local versioned build alone does not produce the complete release assets.

## Publish a stable release

Stable versions use `vMAJOR.MINOR.PATCH` tags. Open **Actions > Release > Run workflow** on GitHub, select `main`, and provide:

- `version`: the semantic tag, such as `v0.3.2`.
- `message`: the annotated tag message and introduction to the generated release notes.

The workflow runs tests, static analysis, and builds across its platform matrix. Before publication, it also checks Windows version metadata, target archives, checksums, reproducibility, the injected CLI version, and the installer contract.

An existing release is rejected. An existing tag is accepted only when it points to the selected commit; otherwise the workflow fails. If the tag is absent, the workflow creates it after verification. Publication requires the verified tag.

Unsigned archives and checksums must be byte-for-byte reproducible for identical source, version, and timestamp inputs. Public checksums must describe the final delivered artifacts.

Linux is the official distribution channel. macOS and Windows artifacts remain unsigned previews. Signing preparation is inactive; see the [code signing policy](code-signing-policy.md).
