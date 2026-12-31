# Diagnose configuration with `arc doctor`

Use `doctor` to inspect a workspace offline. For application code, use [verification](verify.md). If a command is missing from your installed version, see [building from source](../CONTRIBUTING.md).

```sh
arc doctor
arc doctor --verbose
arc doctor --project-root /absolute/path/to/project --json
```

The default root is the invocation directory. A missing workspace produces a warning. The command reads configuration without applying repairs, running scripts or fetching registries.

## Checks

| ID after `doctor.` | What it checks |
| --- | --- |
| `cli-version` | Invoked version |
| `project-root` | Readable directory and safe ancestors |
| `workspace-index` | Root `.archbase/scopes.yaml` |
| `scope-paths` | Sorted, unique directory scopes |
| `local-bundles` | Identity, manifests, typed examples and required files |
| `scope-origin` | Recorded origins and available embedded versions |
| `rule-documents` | Ownership, metadata and filenames |
| `managed-indices` | Active agent blocks and links to owned documents |
| `legacy-indices` | Old per-directory `.archbase/scope.yaml` files |
| `snapshot` | Stable file identities and metadata |

Missing optional files and local customizations are valid. An unknown embedded origin is an error. External origins and unavailable versions remain unverified offline. Invalid configuration can block dependent checks.

## Results

| Exit | Meaning |
| --- | --- |
| 0 | Complete with no errors, possibly with warnings |
| 1 | Complete with configuration errors |
| 2 | Invalid invocation or root |
| 3 | Partial, including blocked checks |
| 130 | Cancelled |

`--verbose` or `-v` expands check details. `--json` takes priority and writes one [versioned result](../schemas/doctor-result.schema.json) to stdout. Each non-pass status includes a reason. Paths are relative or null.

## Read boundaries

Doctor and verify reject traversal, symbolic links and junctions. Use a real directory path. Both exclude known credential paths and check for identity or metadata changes during reads.

| Limit per scan | Maximum |
| --- | ---: |
| Directory entries | 10,000 |
| File reads | 10,000 |
| Individual text file | 1 MiB |
| Total reads | 50 MiB |

Permission failures and exhausted budgets produce incomplete results. The legacy scan skips dependencies, build output, caches and nested Git projects.
