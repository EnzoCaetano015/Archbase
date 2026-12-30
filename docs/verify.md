# Architecture verification

Run `arc verify` from the project root or pass `--project-root <directory>`. The verifier reads the installed architecture and checks the project offline. Use [doctor](doctor.md) for configuration diagnostics. Neither command runs project scripts or fetches registries.

## Commands

```sh
arc verify
arc verify --list
arc verify --debug
arc verify --file internal/domain/order.go --json
arc verify --include 'internal/**' --ignore '**/*_test.go' --no-history
arc verify --history
arc verify --history --json
arc migrate plan
arc migrate plan --target current
arc migrate plan --target /projects/target-project --json
```

`--list` shows individual violations. `--debug` explains the loaded rules and checks, effective scopes and globs, normalized file reasons, exclusions, interruptions and the read budget. Debug output is bounded and omits source content. `--file` accepts one project-relative regular file. Filters use slash-separated globs and exclusions take priority. The invocation directory is the default root. The verifier never searches for a Git ancestor.

The verifier validates the root `.archbase/scopes.yaml`, local bundles and their required files. An invalid child scope blocks evaluation. The nearest scope wins. A managed rule applies when its path glob matches and its pattern matches the active pattern or verified embedded origin. Managed documents take priority over embedded rules with the same ID. The verifier ignores foreign Markdown and agent instruction files as rule sources.

## Executable checks

Add the optional `checks` array to a version 1 rule. The installer preserves it in the managed document's YAML frontmatter. Older rules remain valid. The `rules` strings guide agents and never generate automated findings. See the [rule schema](../schemas/rule.schema.json).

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

A check ID must be unique within its rule. Use `high`, `medium` or `low` for severity. `files` selects project-relative paths within the matching rule scope. `value` depends on the check kind.

| Kind | Languages | Value |
| --- | --- | --- |
| `path` | Any | Required glob for the full project-relative path |
| `name` | Any | Required glob for the base filename |
| `required-file` | Any | Exact project-relative regular file that must exist for each matching file |
| `go-import` | Go | Forbidden import path, including subpackages separated by `/` |

The Go parser reads import declarations, including aliases and grouped imports. Imports are matched by their declared package paths. The check does not load modules, evaluate build tags, follow transitive dependencies or infer package names. For example, `example.com/app/storage/sql` matches the example rule and `example.com/app/storagekit` does not. Invalid syntax, unsupported languages and unresolved relative imports are unassessed. Use `**/*.go` to limit a dependency check to Go.

## Results and exit codes

The [JSON schema](../schemas/verify-result.schema.json) covers verification, history and migration. `arc verify --json` emits a single object with project-relative paths, rule provenance, findings and metrics. Each finding identifies its rule and check, with the file hash, expected and actual values and the import line when applicable. Source snippets are omitted. Identical scans with `--no-history` produce the same output. Operational warnings go to stderr. `--debug` adds an optional `debug` object to JSON output without changing the default shape.

When no files are evaluated, the text output and debug report explain why: missing executable checks, missing scopes, no discovered files, exclusions, scope/rule/glob mismatches or read failures. The diagnostic is guidance, not a conformity result. `arc migrate plan` includes the same guidance when verification is not applicable.

Conformity is the fraction of fully evaluated files that pass every applicable check. Coverage is the fraction of discovered files after exclusions that were fully evaluated. Both are percentages. If a denominator is zero, the corresponding metric is not measurable and the JSON value is `null`. Partial files retain confirmed violations but never count as conforming. Ignored directories are pruned before enumeration.

| Exit | Meaning |
| --- | --- |
| 0 | Complete without violations or no applicable checks |
| 1 | Complete with violations |
| 2 | Invalid invocation, root or configuration |
| 3 | Partial inspection, possibly with confirmed violations |
| 130 | Cancelled |

The reader rejects traversal, links and junctions and revalidates file identities. It skips credential paths, Git metadata, dependencies, common binary formats and `.archbase` during source enumeration. Root `.archbaseignore` and nested `.gitignore` files follow Git-style matching, including negation. Directories such as `.serena-local`, `node_modules`, `.next`, `.turbo`, `.venv`, `dist`, `build`, `coverage`, `playwright-report` and `test-results` are pruned before walking their subtrees. An explicit `--include` path can safely re-include a specific excluded file or directory tree without overriding sensitive paths or `--ignore`. It uses a budget of 10,000 directory entries, 10,000 file reads, 1 MiB per text file and 50 MiB total. A blocked read or exhausted budget is reported as unassessed. Use `--plain` or `TERM=dumb` for plain text. `NO_COLOR` disables colors.

## Local history

Full, completed scans automatically save a snapshot in `.archbase/.verify/`. Add `/.archbase/.verify/` to your project's Git ignore file. Use `--no-history` to disable storage and comparisons. Single-file scans, partial scans, history queries and migration plans do not write records.

Snapshots contain timestamps, a fingerprint of the architecture and filters, file states and the violation count. They contain no code or credentials. The latest compatible scan is the comparison baseline. Changes in rules, versions, checks, scopes or filters can invalidate a comparison. A rise from 80% to 90% is a gain of 10 percentage points.

Records are published atomically under a local lock. The verifier checks the SHA-256 in each filename and keeps the latest 100 valid records. It reports corrupt or incompatible records and skips them. If the history is unavailable, the audit still runs. To clear it, remove only the generated `verify-v1-*.json` files while no scan is running.

## Migration

`arc migrate plan` defaults to `--target current` when the project root contains an unambiguous configured workspace. Use `--target current` explicitly for the installed architecture or `--target <directory>` for another local project containing the target configuration. If the current directory has no configured workspace, the default fails with an actionable error instead of guessing an ancestor or target. The planner checks the current project against that architecture. When no executable checks apply, it reports the blockage and points to `arc verify --debug` without inventing steps. It groups the proposed actions by dependency and identifies deterministic requirements, guidance and decisions that need review. Each step includes evidence, risks, a checkpoint and a validation instruction. The planner never applies changes. It uses the same exit codes as verification.
