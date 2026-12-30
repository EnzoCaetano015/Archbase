# CLI, TUI and provider boundaries

## Terminal presentation (#58)

The shell builds its Cobra commands in `internal/cli/root.go`. The root selects
`runInteractive` only when both streams are terminals and plain mode is off.
The interactive entry point owns the Bubble Tea program, signals and terminal
restoration. Both paths use `Dependencies.operations` to build an
`app.Operations` value. `internal/app` depends on registry, rules and workspace.
It has no dependency on Cobra, Bubble Tea or CLI rendering.

| Dependency | Current layout | Moving the TUI alone |
| --- | --- | --- |
| Command entry | `root.go` passes the command, options and dependencies to `runInteractive`. | The CLI would need to supply streams, context, options and terminal settings through a new entry point. |
| Operation dispatch | `uiModel.start` snapshots the backend and sends typed requests. Shell commands use the same operations. | The same dependency on `internal/app` would remain. |
| Rendering | `tui.go`, `tui_forms.go` and `tui_view.go` use the shared theme, `safeText` and `renderResult` from `presentation.go`. | Importing `cli` from `tui` would create a cycle. Shared rendering would need its own package or callbacks. |
| Tests | Model tests drive messages directly. Terminal lifecycle tests exercise the command entry. | Model tests could move, but the same terminal checks would still require the command entry. |

Keep the TUI in `internal/cli`. A move would add a rendering boundary and
exported entry point without removing a dependency from the model. The current
tests already pair a typed backend with a temporary project. The model ignores
stale read results, cancels reads and waits for confirmed writes before exit.
Run `go test ./internal/cli ./internal/app` to exercise these paths.

## A second provider (#59)

Consider another editor that supports stdio and project-scoped reads. It could
use `arc mcp serve` as it stands. If it needed its own setup or diagnostics,
the following are the relevant extension points.

| Responsibility | Files affected |
| --- | --- |
| Command and configuration | Add a provider-specific command beside `internal/cli/cursor.go` and register it in `internal/cli/root.go` if a separate entry point is needed. |
| Read tools | Build a project-bound service with `internal/mcp/service.go` and register the six shared tools through `NewServerWithOptions` in `internal/mcp/server.go`. |
| Editor behavior | Keep editor-specific protocol handling and tests in its own directory under `internal/providers/`. Add packaging only for an actual distributable plugin. |
| Core | Use the existing workspace, registry, rules and diagnostics packages. The CLI can use `internal/app` for typed operations. These packages need no imports from the provider. |

`internal/providers/cursor/server.go` requires the Cursor workspace hook in
plugin mode, adjusts error payloads for Cursor and starts monitoring on
session initialization. Its approval form and review IDs are specific to
Cursor. A separate provider cannot rely on that hook or on the editor
presenting a trusted form. Keep writes confined to the existing Cursor server
with a reviewed diff, a single-use session-bound approval and workspace
revalidation at commit time.

The standard MCP server stays read-only. There is no second implementation
with which to establish a common provider interface. The dependency direction
is CLI to provider to shared services. Run
`go test ./internal/providers/cursor ./internal/mcp ./internal/app ./internal/cli`
to verify the existing security and dispatch paths.
