# Pattern and rule registries

The embedded catalog works offline. Use the live indexes to find supported stacks and IDs.

| Find | Command | Source |
| --- | --- | --- |
| Patterns | `arc` → **Patterns** → `/` | [Pattern index](../registry/index.yaml) |
| Rules | `arc rules list` | [Rule index](../registry/rules/index.yaml) |
| Pattern files | `arc inspect next/page@1234` | [Example manifest](../registry/next/page/1234/manifest.yaml) |
| Rule scopes | `arc rules inspect architecture/next-modular@1` | [Example rule](../registry/rules/architecture/next-modular/1/rule.yaml) |

## Git sources

Pass global flags to the command that needs the remote. This example pins the public catalog to a release tag.

```sh
arc --registry-url https://github.com/EnzoCaetano015/Archbase.git --registry-ref v0.12.4 --registry-subdir registry rules list
```

| Flag | Value |
| --- | --- |
| `--registry-url` | Public HTTPS or Git URL, or an absolute `file://` URL |
| `--registry-ref` | Branch or tag, default `main` |
| `--registry-subdir` | Directory containing `index.yaml`, default repository root |
| `--registry-cache-dir` | Absolute local cache path |
| `--registry-ttl` | Refresh interval, default `15m` |

Use a URL without credentials. HTTP, SSH and authenticated registries are unsupported.

1. The configured source takes priority over the embedded catalog.
2. A missing ID falls back to the next source. Invalid content stops resolution.
3. A failed refresh may use a fully validated cached checkout with a stale warning. Invalid caches and cancelled operations return errors.

Patterns and rules share the checkout and lock. Each catalog validates its own entries.

## Publish a catalog

```text
registry/
├── index.yaml
├── next/page/1234/
│   ├── manifest.yaml
│   └── Example/
│       ├── Example.tsx.md
│       ├── Example.hook.ts.md
│       └── Example.utils.ts.md
└── rules/
    ├── index.yaml
    └── architecture/next-modular/1/rule.yaml
```

- Sort both indexes by ID. Match each entry's ID and version to its document.
- Use normalized relative paths and include every required file. Symlinks and traversal fail validation.
- The rules directory is optional. Each rule must reference resolvable patterns.
- See [schemas](schemas.md) and [typed examples](workspace.md#typed-markdown-examples) before adding a bundle.
