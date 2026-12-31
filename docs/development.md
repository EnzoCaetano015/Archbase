# Development

Start with [CONTRIBUTING.md](../CONTRIBUTING.md) for setup, build and tests. Keep Go packages under `internal/` and follow the [project rules](../AGENTS.md).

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

## Change checklist

| Area | What to check |
| --- | --- |
| CLI and TUI | Keep typed operations in `internal/app` and shared rendering in `internal/cli`. Check 60, 80 and 120 columns, cancellation and terminal restoration. |
| Catalog | Keep IDs sorted, validate required files and preserve local customization. |
| Public YAML | Update [schemas](schemas.md), tests and docs together. |
| Provider | Keep editor-specific behavior in `internal/providers/<name>`. Register its entry point in `internal/cli`. |
| Portal | Use Node.js 24+ and run `npm run build` then `npm run check` in `site/`. |
| Skills | Follow the [package and evaluation guide](skills.md#build-and-verify-starter). |

The CLI and TUI share one backend. The TUI uses the CLI theme and result renderer, so keeping them together avoids a dependency cycle.

A second provider can reuse the six read tools through `NewServerWithOptions` in `internal/mcp`. Keep editor hooks, consent forms and session handling provider-specific. Only the dedicated Cursor server can write after review.

## CI checks

The [matrix](../.github/workflows/ci.yml) tests, builds and runs vet on Linux, macOS and Windows with Go 1.26 and 1.27. Linux with Go 1.27 also runs these checks.

```sh
gofmt -l cmd internal registry schemas
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race ./... -timeout 20m
```

Use LF line endings for the formatting check. Race detection requires CGO and a supported C compiler.

## Cursor packaging

Use Node.js 24+ for plugin tests. Build the fixture in a fresh directory from a clean checkout.

```sh
go run ./internal/release/cmd/package -tag v9.8.7 -source-epoch "$(git show -s --format=%ct HEAD)" -output dist
python3 .github/scripts/package_cursor.py v9.8.7 dist
ARCHBASE_TEST_TAG=v9.8.7 ARCHBASE_TEST_RELEASE="$PWD/dist" node --test plugins/archbase-agent/test/*.test.mjs
go test ./internal/providers/cursor ./internal/mcp ./internal/diagnostics
```

Before publishing a plugin update, compare the committed `runtime.json` with the release ZIP, update the manifest version and test approval and refusal in Cursor.

After publishing a new runtime, verify the release ZIP checksum and copy its `runtime.json` into `plugins/archbase-agent/` to update the GitHub marketplace. Compare all six hashes with the release checksum manifest. Test both installation methods with no project selected, then select a folder and call `list_project_scopes`.

## Publish a stable release

1. Open **Actions → Release → Run workflow** on `main`.
2. Provide a stable `vMAJOR.MINOR.PATCH` tag and a release message.
3. The [workflow](../.github/workflows/release.yml) verifies the platform matrix, version metadata, installers, checksums and reproducibility. It creates a missing tag after validation. An existing tag must match the selected commit.
4. Confirm the published archives and checksums. See [release integrity](code-signing-policy.md).

## Historical records

The [planning check](proposals/verify-contracts.ps1) still validates historical examples and schemas. For runtime behavior use [doctor](doctor.md) and [verify](verify.md).

| Work | Evidence |
| --- | --- |
| Architecture refactor | [PR #54](https://github.com/EnzoCaetano015/Archbase/pull/54) · [Baseline](https://github.com/EnzoCaetano015/Archbase/blob/3156bdbbf359869261949a16590cf8db332385dd/docs/refactoring-baseline.md) · [Performance](https://github.com/EnzoCaetano015/Archbase/blob/3156bdbbf359869261949a16590cf8db332385dd/docs/refactoring-performance.md) · [Results](https://github.com/EnzoCaetano015/Archbase/blob/3156bdbbf359869261949a16590cf8db332385dd/docs/refactoring-results.md) |
| Core workflows | [PR #61](https://github.com/EnzoCaetano015/Archbase/pull/61) · [Comparison](https://github.com/EnzoCaetano015/Archbase/blob/3156bdbbf359869261949a16590cf8db332385dd/docs/refactoring-follow-up.md) |
| Catalog and TUI | [PR #69](https://github.com/EnzoCaetano015/Archbase/pull/69) · [Validation](https://github.com/EnzoCaetano015/Archbase/blob/3156bdbbf359869261949a16590cf8db332385dd/docs/refactoring-simplification.md) |
