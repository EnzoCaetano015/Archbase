# Workspace and scopes

| Concept | Purpose | Example |
| --- | --- | --- |
| Pattern | Structure of one code type | `next/page@1234` |
| Scope | Active pattern for a directory | `src/pages/admin` |
| [Rule](rules.md) | Responsibilities, paths and dependencies | `architecture/next-modular@1` |

## Scope selection

```sh
arc add next/page@1234 src/pages
arc create pages-standard src/pages/admin --from next/page@1234
arc resolve src/pages/admin/Dashboard.tsx
```

Archbase selects the deepest matching directory. Here, `Dashboard.tsx` uses `local/pages-standard@1`. The parent still uses `next/page@1234`.

- Targets can be future paths. `src/pages` matches `src/pages/admin` but excludes `src/pages-old`.
- The entire index must be valid. An invalid child stops resolution.
- Each scope has an independent copy. Switching patterns keeps the previous bundle. Reinstalling a stored ID in the same scope reports a collision.

| Command | Project root |
| --- | --- |
| `add`, `create` | Invocation directory, unless `--project-root` is set |
| `resolve`, local `inspect` | Nearest ancestor with `.archbase`, unless `--project-root` is set |
| Terminal UI | Displayed project directory |
| MCP | Configured server root, default `.` |

CLI positional paths are relative to the invocation directory. When working from outside the project, pass the root and target as absolute paths.

## Storage

```text
project/
└── .archbase/
    ├── scopes.yaml
    ├── rules/
    │   └── architecture-next-modular-1.md
    └── patterns/
        ├── src--pages/next--page--1234/
        └── src--pages--admin/local--pages-standard--1/
            ├── manifest.yaml
            └── Example/Example.tsx.md
```

The [workspace index](../schemas/workspace.schema.json) stores sorted, unique directory scopes. The root uses `.` and the storage label `_root`. A derived pattern records its original registry, ID and version in `origin`.

Use the **Root** printed by `arc resolve` to locate a bundle. Existing hashed directories remain readable. Legacy per-directory `scope.yaml` files require manual setup in the central workspace. Back up customized examples first.

<details>
<summary>How storage names are encoded</summary>

- `--` separates segments. Uppercase, unsafe bytes, literal `~` and ambiguous hyphens use lowercase `~xx` escapes.
- Reserved Windows device names and a literal `_root` scope escape the first byte.
- Labels over 120 bytes use a readable prefix and `~h` plus 16 SHA-256 hex digits. Collisions stop installation.

</details>

## Typed Markdown examples

Edit the code inside a single UTF-8 fence. Preserve the language and matching delimiters. Keep the rest of the document empty.

````markdown
```typescript
export const label = "Example"
```
````

| Manifest field | Example |
| --- | --- |
| `source` | `label.ts.md` |
| `destination` | `{{Name}}/label.ts` |
| `format` | `markdown-code` |
| `required` | `true` |

Installation preserves the Markdown document. [MCP](mcp.md) returns the extracted code and language. Raw UTF-8 text without NUL bytes becomes typed Markdown with LF endings and one final newline. Binary files stay raw.

<details>
<summary>Language names and aliases</summary>

| Files | Fence |
| --- | --- |
| `.ts` | `typescript` or `ts` |
| `.js`, `.mjs`, `.cjs` | `javascript` or `js` |
| `.cs` | `csharp` or `cs` |
| `.py` | `python` |
| `.yaml`, `.yml` | `yaml` or `yml` |
| `.md`, `.sh` | `markdown` or `md`, `bash` or `sh` |
| `.php` | `php` |
| `.R`, `.r` | `r` |
| `.rs` | `rust` |
| `.swift` | `swift` |
| `.tsx`, `.jsx`, `.java`, `.dart`, `.astro`, `.json`, `.go`, `.html`, `.css`, `.sql` | Extension without the dot |
| Other | `text` or `plaintext` |

</details>

## Write safety

Pattern and rule writes share the cancellable project lock `.archbase.lock`. Failed writes roll back the staged changes. After a crash, confirm that no writer is running before clearing a stale lock.
