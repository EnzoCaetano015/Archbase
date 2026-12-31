# Public schemas

Archbase validates YAML through its JSON data model using JSON Schema Draft 2020-12. Version 1 documents declare `schemaVersion: 1`.

## Workspace and catalog

| Schema | Contract |
| --- | --- |
| [Manifest](../schemas/manifest.schema.json) | Pattern identity, version, structure and declared files |
| [Workspace](../schemas/workspace.schema.json) | Root `.archbase/scopes.yaml` and sorted scopes |
| [Scope](../schemas/scope.schema.json) | Directory, active pattern, origin and behavior |
| [Rule](../schemas/rule.schema.json) | Pattern associations, restrictions and optional checks |

- Pattern IDs use `stack/type@id`, such as `next/page@1234`. Versions use SemVer.
- Source and destination paths must be unique and confined. Required files must exist. Optional files can report `present: false`.
- A local scope needs `pattern.root` below `.archbase`. The root path is `.`. See [scope selection](workspace.md#scope-selection).
- Rule associations use normalized relative globs. Duplicate pairs and blank restrictions fail validation.
- Manifest formats include `raw` (default) and [`markdown-code`](workspace.md#typed-markdown-examples).

## JSON results and skill delivery

| Schema | Contract |
| --- | --- |
| [Doctor](../schemas/doctor-result.schema.json) | Ten configuration checks and their states |
| [Verify](../schemas/verify-result.schema.json) | Scans, local history and migration plans |
| [Skill manifest](../schemas/skill-manifest.schema.json) | Package files and selected RuleIDs |
| [Catalog lock](../schemas/skill-catalog-lock.schema.json) | Revision and source hashes |
| [Evaluation suite](../schemas/skill-eval-suite.schema.json) | Prompts, fixtures and assertions |
| [Evaluation result](../schemas/skill-eval-result.schema.json) | Identity, transcript, evidence and review status |

## Compatibility

Core objects reject unknown fields. Use `metadata` for supported extensions. Adding optional fields can preserve the version. Renaming or removing a field, changing its meaning or narrowing accepted values requires a new version.
