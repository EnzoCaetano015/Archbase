# Archbase Agent for Cursor

The plugin connects a single local Cursor workspace to the Go core. It uses the embedded catalog and the same auditor as [arc verify](verify.md). The standard [MCP server](mcp.md) remains read-only. The dedicated `arc mcp cursor` server accepts authorized changes over stdio.

## Installation and compatibility

The repository's [marketplace manifest](../.cursor-plugin/marketplace.json) points to the [Archbase Agent plugin](../plugins/archbase-agent/README.md). Once the listing is approved, open **Customize → Browse Marketplace** in Cursor and select **Archbase Agent → Add to Cursor → Add to Project**. Use a single local project. If the editor reports `Workspace collection is not available`, use **Agents Window → Customize** to install it for that project, then open the project in the editor.

Before installation, check **Customize → MCPs** for existing `archbase-agent` sources. Remove old test copies and disable any standalone server with the same name in your test projects. A duplicate server can answer a tool call using another project's configuration. In the editor, confirm that the plugin provides the server and that `list_project_scopes` matches the project's `.archbase/scopes.yaml` before requesting changes.

### Test the repository before publication

With the desired commit checked out in a local Git repository, open **Customize → Plugins → Add → From Local Repository** and select the repository root containing `.cursor-plugin/marketplace.json`. Select **Archbase Agent** from the imported catalog and install it for the test project. In Cursor 3.36.19 on Windows this route worked when automatic discovery of the extracted ZIP did not. If Git reports `missing config value GIT_CONFIG_VALUE_0` when resolving the local repository, restart Cursor from the Windows Start menu and reopen the project.

### Local installation from a release

Download `archbase-agent_<tag>_cursor.zip` and its `.zip.sha256` file from the [Archbase release](https://github.com/EnzoCaetano015/Archbase/releases/latest). Compare the archive's SHA-256 with the checksum file before extraction. The package includes `.cursor-plugin/plugin.json` and `runtime.json`, which pins the matching stable Archbase tag and each runtime archive's SHA-256.

| Platform | Architectures | Distribution |
| --- | --- | --- |
| Linux | amd64, arm64 | Official |
| Windows | amd64, arm64 | Unsigned preview |
| macOS | amd64, arm64 | Unsigned preview |

The launcher uses Node.js 22 or later on the existing PATH and the system `tar` utility. Git is required for the optional local guard. The plugin needs no manually installed `arc` and makes no PATH changes. It requires a Cursor client with local stdio MCP, workspace and plugin path expansion, and form elicitation. Use a single local project folder. A remote or multi-root workspace needs a separately selected local folder.

1. Extract the ZIP into `~/.cursor/plugins/local/` so the manifest is at `~/.cursor/plugins/local/archbase-agent/.cursor-plugin/plugin.json`. On Windows, use `%USERPROFILE%\.cursor\plugins\local`. Reload Cursor and open one local project. In clients that discover local plugins automatically, check **Customize → Plugins** for Archbase Agent. In **Customize → MCPs**, check that `archbase-agent` is connected. If the server is disabled, review its command and enable the source. Start a new chat and check that the skill is available.
2. On first use, allow access to the official GitHub release. The launcher selects the OS and CPU archive, verifies the pinned digest, extracts only `arc` or `arc.exe`, checks its version and publishes it to `~/.archbase-cursor/<tag>-<os>-<arch>/`. The archive and executable are checked again on reuse. Once provisioned, the server and guard work offline.
3. In the chat, ask “Configure the architecture of this project with Archbase.” Choose a pattern, rule and scope from the detected options. Review the proposed changes and confirm only the intended operation in the Cursor form.

## Architecture and permissions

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

The launcher supplies the project root once. The plugin's `preToolUse` hook adds the active window's root to every Archbase tool call. The server checks it before processing the request and rejects missing or mismatched roots. This protects against a stale connection when several Cursor windows are open. The check never changes the configured project. Source paths must be project-relative. Project reads use the confined diagnostic reader and exclude credentials, dependency trees and Git internals. Guard management is restricted to the resolved pre-push hook inside the project. The plugin does not execute project code, fetch registry data or start an HTTP listener.

`preview_change` validates a typed request and returns changes with a single-use review ID. For architecture changes, the service prepares a private scratch copy of the managed inputs, runs the same workspace and rule services used by the CLI, and compares the resulting files. The scratch directory is removed after preparation. The actual workspace is untouched by the preview.

`apply_change` accepts only a review ID. Review the diff and use Cursor's confirmation button to apply it. The ID is session-specific and expires after five minutes. It is consumed even on refusal. The server rechecks the operation under the shared project lock and compares the fingerprint of the preview, inputs and outputs. A changed file, missing form, timeout, cancellation or refusal prevents the write. An approved operation uses the existing rollback logic and then runs the shared auditor. A failed or partial diagnostic is reported separately from the write result.

The server supports the legacy `elicitation/create` flow and the newer MCP input-request round trip. This boundary relies on the trusted Cursor client presenting the form to a person. An arbitrary MCP client can impersonate a user. A tool approval setting, comment in a file or text in chat is insufficient for the server's form check.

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

The operation names are values of `preview_change.action`. For example, a setup request can use the following payload.

```json
{"action":"setup","scope":"src/pages","pattern":"next/page@1234","rule":"architecture/next-modular@1","name":"pages-standard"}
```

An edit to a pattern creates a new local bundle with a new name. Supply its active ID, exact scope, declared source file and typed Markdown. The previous bundle stays on disk. Removing a scope preserves its bundle. Removing an active pattern requires that no other scope or installed rule depend on it. Rule creation and editing require a complete canonical YAML rule and matching ID. Only the Cursor format is activated. Other active indices stay synchronized and external text is preserved.

For a correction, review the exact replacement before confirming. The server rejects ambiguous matches and large batches. Each migration step needs its own review. Check the returned verification before proceeding. A migration plan shows the current audit and the proposed target audit. The agent can explain alternatives, but only explicit checks establish violations.

## Continuous feedback

The server polls bounded file metadata every two seconds while connected. It rechecks changes, including manual saves, and keeps the latest result in memory. A new violation after the initial scan triggers a desktop notification with the project, location, rule and severity. Saving unrelated changes to the same file does not repeat the same alert. A clean scan clears the alert.

Desktop notifications require OS support and permission. Linux uses `/usr/bin/notify-send`, Windows uses the notification area and macOS uses `osascript`. The `sessionStart` and `postToolUse` hooks supply diagnostics to the chat when a conversation starts and after agent writes or deletions. During an idle chat, use `latest_diagnostics` to inspect the saved result without another scan. The client controls the display of MCP log notifications.

Set `ARCHBASE_NOTIFY=0` in the local Cursor process environment to silence desktop alerts, or `ARCHBASE_WATCH=0` to disable background checks and hooks. Restart Cursor to apply the setting.

Structural checks work across languages. Import checks currently cover Go. Prose-only rules, unsupported languages, partial checks and files with no applicable checks have the same limits as the CLI. Monitoring does not save verification history.

## Local Git guard

Ask the agent to install the guard, review the diff and approve the change. Git resolves `core.hooksPath`. The plugin preserves supported existing shell hooks and refuses paths outside the project. The guard uses the cached runtime, checks the working tree offline and blocks a push on violations or incomplete execution. It does not inspect remote policies or guarantee that the working tree matches the commits being pushed.

For a deliberate exception, set `ARCHBASE_SKIP_VERIFY=1` only for that push. Existing hooks still run.

```sh
ARCHBASE_SKIP_VERIFY=1 git push
```

On Windows, use Git Bash for this example. The guard is local and removable. It is not branch protection.

## Updates, troubleshooting and removal

- **Missing runtime or checksum mismatch** — Check that the package includes `runtime.json` and that the matching official release is available. Verify the installation directory and executable permissions. Do not run a failed download.
- **No confirmation form** — Check the client's MCP form support and reopen the project. Missing or declined approval leaves the project untouched.
- **`workspace_mismatch` or missing tools** — Open the intended local folder in the editor and use **Customize → MCPs → archbase-agent → Reload**. The standalone Agents window may not supply a workspace path to the plugin. Retry the read before requesting a new preview. Check the project path in the confirmation form. Use only the server supplied by the plugin.
- **Stale review** — Request a new diff after edits or restarting the IDE.
- **No measurable checks** — Inspect the active scope and add explicit checks to an applicable rule. An architecture described only in prose has no executable checks.
- **Guard unavailable** — Confirm Git is installed, the hook is inside the workspace and the runtime still exists. Remove the guard before deleting its runtime.

To update, install the new plugin package. A different pinned tag provisions a separate cache entry. Remove and reinstall the guard to point it at the new runtime. To uninstall, first request `remove_guard` if it was installed, then remove the plugin from Cursor. Optional cache cleanup is safe after closing the runtime and checking that no other project uses it. Keep `.archbase/` and all project instructions.

## Packaging and validation

For Marketplace submission, use the public repository URL. Before submission or a plugin update, check that the committed `plugins/archbase-agent/runtime.json` matches the `runtime.json` in the published plugin ZIP and that the plugin scripts target that release. Update the plugin manifest version when publishing changes. Test with `ARCHBASE_TEST_TAG` set to the pinned tag and `ARCHBASE_TEST_RELEASE` set to the directory containing its official archives and checksum manifest. The [publisher application](https://cursor.com/marketplace/publish) requires a signed-in account. The store reviews submissions before listing them.

The release workflow builds the ZIP and its checksum twice and compares both outputs. For a local build, use the checksum manifest from the matching stable release and a directory without an existing plugin archive.

```sh
python3 .github/scripts/package_cursor.py vX.Y.Z dist
ARCHBASE_TEST_TAG=vX.Y.Z ARCHBASE_TEST_RELEASE="$PWD/dist" node --test plugins/archbase-agent/test/*.test.mjs
go test ./internal/providers/cursor ./internal/mcp ./internal/diagnostics
```

For the full local fixture, build `v9.8.7` with `internal/release/cmd/package` in a temporary directory and set `ARCHBASE_TEST_RELEASE` to that directory. The fixture uses a local MCP client, a bare Git remote and local release archives. It tests refusal, installation, restart, verification, planning, a blocked push, an explicit bypass, correction and removal. Test the same flow in the actual Cursor chat before public distribution, including automatic tool approval with a declined form.
