# Architecture rules

Use `arc rules list` for the current [catalog](../registry/rules/index.yaml). Rules associate project globs with pattern IDs and describe responsibilities and dependencies.

## Inspect and activate

```sh
arc rules inspect architecture/next-modular@1
arc rules add architecture/next-modular@1 --format agents
```

The destination defaults to the current directory. Use `--destination <directory>` for another project. The first export also initializes an empty `.archbase/scopes.yaml` if needed.

## Agent files

Each RuleID has one owned document. For example, `architecture/next-modular@1` becomes `.archbase/rules/architecture-next-modular-1.md`.

| `--format` | Managed index |
| --- | --- |
| `agents` | `AGENTS.md` |
| `claude` | `CLAUDE.md` |
| `cursor` | `.cursor/rules/archbase.mdc` |
| `copilot` | `.github/copilot-instructions.md` |

- Repeat `rules add` with another format to activate it. Every active index then stays synchronized.
- A complete block between `<!-- archbase:rules start -->` and `<!-- archbase:rules end -->` activates the index. Entries link to the shared documents in ID order.
- Agents must open the applicable documents before editing. Links alone do not load their content.
- Cursor requires valid YAML frontmatter with `alwaysApply: true`. Incompatible frontmatter blocks installation even with `--overwrite`.

## Updates and conflicts

| Situation | Result |
| --- | --- |
| Identical owned document | Reuse the file |
| Changed document with the same RuleID | Require `--overwrite` |
| Foreign file, filename collision or invalid markers | Stop before writing |
| External instructions | Preserve their bytes, including line endings |

The compatibility flag `--merge` has no effect. A rule update also cleans up recognized legacy exports for that ID.

## Remove managed rules

```sh
arc remove architecture/next-modular@1
arc remove --all
```

Removal works offline. It checks ownership, cleans recognized legacy exports and updates the active indices. The last removal leaves the native entry files in place. Patterns, scopes and external instructions remain available.

Writes use the [workspace lock](workspace.md#write-safety) and roll back together. Markdown links alone never authorize deletion.

## Write a rule

Use the [rule schema](../schemas/rule.schema.json) and normalized project-relative globs like `src/pages/**`. Each path and pattern pair must be unique. All referenced patterns must resolve. Use meaningful restrictions in `rules` and add [executable checks](verify.md#executable-checks) for automated verification.
