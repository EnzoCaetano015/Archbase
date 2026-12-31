# Verify architecture and plan a migration

Run from the project root or pass `--project-root <directory>`. Verification works offline. For configuration errors, start with [doctor](doctor.md).

| Goal | Command |
| --- | --- |
| Review coverage and conformity | `arc verify` |
| See individual violations | `arc verify --list` |
| Explain exclusions and missing checks | `arc verify --debug` |
| Check one file | `arc verify --file internal/domain/order.go --json` |
| Filter a scan without saving it | `arc verify --include 'internal/**' --ignore '**/*_test.go' --no-history` |
| Read saved scans | `arc verify --history` |
| Plan a migration | `arc migrate plan` |

## Which checks apply?

1. Validate `.archbase/scopes.yaml` and local bundles. An invalid child blocks evaluation.
2. Select the [nearest scope](workspace.md#scope-selection).
3. Match the rule's path glob and the active pattern or verified embedded origin. An owned rule takes priority over an embedded rule with the same ID.
4. Apply executable checks to matching files. Prose in `rules` guides agents.

## Executable checks

Add `checks` to a [version 1 rule](../schemas/rule.schema.json). Each check needs a unique ID, severity (`high`, `medium` or `low`) and project-relative `files` glob.

```yaml
schemaVersion: 1
id: architecture/domain@1
name: Domain boundaries
version: 1.0.0
scopes:
  - path: internal/domain/**
    pattern: local/domain@1
rules:
  - Keep the domain independent from storage.
checks:
  - id: no-storage
    kind: go-import
    severity: high
    files: internal/domain/**/*.go
    value: example.com/app/storage
  - id: domain-name
    kind: name
    severity: low
    files: internal/domain/**/*.go
    value: '*_domain.go'
```

| Kind | Required value |
| --- | --- |
| `path` | Glob for the full project-relative path |
| `name` | Glob for the base filename |
| `required-file` | Exact project-relative file required for each match |
| `go-import` | Forbidden Go package path, including subpackages |

The Go parser reads direct imports, including aliases and groups. The example flags `example.com/app/storage/sql` and allows `example.com/app/storagekit`. Invalid syntax, unsupported languages and unresolved relative imports are unassessed.

## When no files are evaluated

Run `arc verify --debug` and check these conditions in order.

- **Scope** — Is a pattern active for the target path?
- **Rule** — Does the rule match that pattern or its origin? Does it have `checks`?
- **Files** — Do the scope and file globs match? Check `.archbaseignore`, nested `.gitignore` and command filters.
- **Reads** — Check permissions, links and the [read budget](doctor.md#read-boundaries).

The scanner skips dependencies, build output and caches. An explicit `--include` path can restore a specific ignored file or tree. Sensitive paths, Git metadata, `.archbase` and explicit `--ignore` exclusions retain priority.

## Results and exit codes

| Metric | Calculation |
| --- | --- |
| Coverage | Fully evaluated files ÷ files discovered after exclusions |
| Conformity | Fully evaluated files passing every check ÷ fully evaluated files |

A zero denominator produces `null` in JSON. Partial files retain confirmed violations and stay outside the conformity calculation.

| Exit | Meaning |
| --- | --- |
| 0 | Complete without violations, or no applicable checks |
| 1 | Complete with violations |
| 2 | Invalid invocation, root or configuration |
| 3 | Partial inspection |
| 130 | Cancelled |

The [JSON contract](../schemas/verify-result.schema.json) covers scans, history and plans. Findings include rule and check IDs, hashes, expected and actual values and import lines where applicable. Debug output omits source text. Warnings go to stderr.

## Local history

Completed project scans save up to 100 valid records in `.archbase/.verify/`. Add `/.archbase/.verify/` to your project's Git ignore file. Records store timestamps, criteria fingerprints, file states and violation counts.

- `arc verify --history --json` reads records separately from scan options.
- `--no-history` disables storage and comparisons. Single-file scans, partial scans and plans skip storage.
- Comparisons use the latest compatible scan. Changes to rules, scopes or filters can reset the baseline.
- Corrupt records are reported and skipped. To clear history, stop scans and remove only generated `verify-v1-*.json` files.

## Migration

```sh
arc migrate plan
arc migrate plan --target /projects/target-project --json
```

The default target is `current` and requires an unambiguous workspace. A directory target supplies another project's architecture. The plan lists dependencies, evidence, risks and validation steps. It uses the same exit codes as verification and leaves files untouched.
