# Archbase Agent for Cursor

The plugin connects one local project to `arc mcp cursor`. Use the [standard MCP server](mcp.md) for read-only access.

## Installation

**Requirements** · Node.js 22+ on `PATH`, system `tar`, local stdio MCP and Cursor confirmation forms. Git is required for the optional guard.

### 1. Search the plugin marketplace

Open **Ctrl + Shift + P → Open Customize → Plugins → Browse Marketplace** and search for **Archbase Agent**. If an installable result is available, select it and install.

Archbase Agent does not currently have an approved public marketplace listing. If it does not appear in search, use the GitHub marketplace import below. Repository import does not imply public marketplace approval.

### 2. Fallback: import the GitHub marketplace

Follow these steps in Cursor:

```text
Ctrl + Shift + P
Open Customize
Plugins
Browse Marketplace
Add Marketplace
Import from GitHub
Repository URL: https://github.com/EnzoCaetano015/Archbase
Scope: User
Import
Personal → Archbase Agent → Install
```

### 3. Last fallback: install the release ZIP

If GitHub marketplace import or installation fails, download `archbase-agent_<tag>_cursor.zip` and its `.zip.sha256` from the same [release](https://github.com/EnzoCaetano015/Archbase/releases/latest). Verify SHA-256 and extract into `~/.cursor/plugins/local/`. On Windows, use `%USERPROFILE%\.cursor\plugins\local`.

The ZIP should place the manifest at `archbase-agent/.cursor-plugin/plugin.json` below the local plugin directory. Reload Cursor and open a single local project. For remote or multi-root workspaces, select a separate local folder.

### Connect the plugin

In the Agent Window, use **Open Workspace** to select one local project. If the chat shows **Start from scratch**, select the project before checking the MCP connection.

1. Check **Customize → MCPs** for one active `archbase-agent` source. Disable duplicate test servers.
2. Allow the first runtime download. The launcher verifies the pinned digest and executable version from `runtime.json` and caches the binary under `~/.archbase-cursor/<tag>-<os>-<arch>/`. Later use works offline.
3. Start a chat and compare `list_project_scopes` with the project's `.archbase/scopes.yaml`. Ask the agent to propose a setup for your project.

If the output says `Open a single local workspace in Cursor`, the launcher could not resolve the project directory. Select the folder and reload `archbase-agent` in that window. If the Windows Agent Window still passes a literal `${workspaceFolder}`, fully exit Cursor and run this command in PowerShell 7.4 or later from the project directory. The variable applies only to the child process. Restart Cursor for a different project.

```powershell
Start-Process -FilePath "$env:LOCALAPPDATA\Programs\cursor\Cursor.exe" -ArgumentList '--glass' -Environment @{ workspaceFolder = (Get-Location).Path }
```

Linux is official. macOS and Windows use [unsigned previews](installation.md).

## Review a change

```mermaid
flowchart LR
  Cursor[Cursor skill and hooks] --> Bootstrap[Local runtime launcher]
  Bootstrap -->|stdio| Agent[Dedicated Cursor MCP]
  Agent --> Read[Catalog and workspace services]
  Agent --> Audit[Shared Go auditor and planner]
  Agent --> Preview[Private staging and diff]
  Preview --> Form[Cursor confirmation]
  Form -->|approved and unchanged| Write[Locked project transaction]
  Write --> Audit
  Guard[Optional Git pre-push] --> Audit
```

- The workspace hook supplies the active window's root. The server rejects a missing or mismatched root before processing a call.
- `preview_change` prepares a diff in a temporary workspace. Check the project, paths and complete diff.
- `apply_change` takes only the review ID. The ID is single-use, tied to the session and expires after five minutes. A refusal consumes it.
- Approve only through the trusted Cursor form. Chat text and tool settings cannot authorize a write. Use the plugin's server with a trusted client.
- The server rechecks the inputs under the project lock. A changed file, missing form, timeout or cancellation blocks the write. Review the verification result separately from the write result.

## Chat operations

| Goal | Tools and operations |
| --- | --- |
| Identify available choices | `architecture_catalog`, `search_patterns`, `get_pattern` |
| Inspect the project | `list_project_scopes`, `resolve_pattern`, `get_pattern_files`, `get_scope_rules` |
| Configure a project | `setup` with a compatible catalog pattern and rule, optional local name and scope |
| Manage patterns | `install_pattern`, `create_pattern`, `edit_pattern`, `remove_pattern` |
| Manage scopes | `set_scope`, `remove_scope` |
| Manage rules | `install_rule`, `create_rule`, `edit_rule`, `remove_rule` |
| Verify and explain | `verify_architecture` with optional `files`, `latest_diagnostics` |
| Plan migration | `plan_migration` with current architecture, catalog pattern and optional rule, or a project-relative target directory |
| Apply one source change | `correct` or `migrate` with `file`, unique exact `before` text and `after` replacement |
| Manage the Git guard | `install_guard`, `remove_guard` |

Use the operation name in `preview_change.action`.

```json
{"action":"setup","scope":"src/pages","pattern":"next/page@1234","rule":"architecture/next-modular@1","name":"pages-standard"}
```

Pattern edits create a new local bundle. Removing a scope keeps its bundle. Removing an active pattern requires clearing other scope and rule references. Rule edits require canonical YAML with the matching ID. Only Cursor is activated, and already active indices stay synchronized.

For `correct` and `migrate`, review one exact replacement at a time. Ambiguous matches fail. Check the returned scan before the next step.

## Monitoring and Git guard

The server checks metadata every two seconds while connected. New violations after the first scan can trigger desktop alerts. Use `latest_diagnostics` for the latest in-memory result. Monitoring skips history.

| Setting | Effect |
| --- | --- |
| `ARCHBASE_NOTIFY=0` | Silence desktop alerts |
| `ARCHBASE_WATCH=0` | Disable background checks and hooks |

Restart Cursor after changing its environment. See [verification](verify.md) for check coverage and limits.

The optional pre-push guard checks the local working tree and blocks violations or incomplete scans. It respects supported existing shell hooks and requires the hook path to stay inside the project. Review and approve `install_guard` or `remove_guard` in Cursor.

For a deliberate exception, use `ARCHBASE_SKIP_VERIFY=1 git push` in a POSIX shell or Git Bash. Other hooks still run.

## Troubleshooting

| Symptom | Action |
| --- | --- |
| Workspace unavailable | Use **Agents Window → Customize**, then reopen the project in the editor. |
| `workspace_mismatch` or missing tools | Open the intended folder and reload `archbase-agent` under **Customize → MCPs**. |
| Missing runtime or failed checksum | Check the package's `runtime.json`, release availability and permissions. Discard failed downloads. |
| No approval form | Check client form support and reopen the project. |
| Stale review | Request a new preview after edits or restart. |
| No measurable checks | Inspect scopes and [executable checks](verify.md#executable-checks). |
| Guard unavailable | Check Git, the hook path and the cached runtime. |

For updates, install the new package and reinstall the guard against its pinned runtime. For removal, uninstall the guard first, then the plugin. Keep project instructions and `.archbase`. See [plugin validation](development.md#cursor-packaging) for maintainers.
