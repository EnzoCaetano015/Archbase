# First project with Next.js

After [installing Archbase](installation.md), use Bash or PowerShell to try the embedded catalog offline in a new directory.

## 1. Install a pattern

```sh
mkdir archbase-next-demo
cd archbase-next-demo
arc add next/page@1234 .
arc resolve src/pages/Home.tsx
```

The root scope `.` now uses `next/page@1234`. The target file can be a future path. Archbase stores the example under `.archbase`.

## 2. Customize a nested scope

```sh
arc create pages-standard src/pages/admin --from next/page@1234
arc resolve src/pages/admin/Dashboard.tsx
```

Open `Example/Example.tsx.md` under the printed **Root**. Edit the code inside the `tsx` fence and save. Run `arc inspect src/pages/admin/Dashboard.tsx` to check the active bundle.

| Target | Scope | Active pattern |
| --- | --- | --- |
| `src/pages/Home.tsx` | `.` | `next/page@1234` |
| `src/pages/admin/Dashboard.tsx` | `src/pages/admin` | `local/pages-standard@1` |

The admin copy keeps its origin and your edits. See [how scopes resolve](workspace.md#scope-selection).

## 3. Share a rule

```sh
arc rules inspect architecture/next-modular@1
arc rules add architecture/next-modular@1 --format agents
arc doctor
```

The agent index in `AGENTS.md` links to the shared document in `.archbase/rules`. Choose another [format](rules.md#agent-files) to activate it alongside AGENTS.

**Expected result** · `arc doctor` checks the configuration. `arc verify --debug` reports no applicable checks because this rule contains guidance only. See [executable checks](verify.md#executable-checks) for an example.

## Next steps

- Run `arc` for the [interactive UI](terminal-ui.md) or `arc --help` for shell commands.
- Connect a [read-only MCP client](mcp.md) to inspect the admin example.
- Configure a [public Git registry](registry.md#git-sources) for a team catalog.
