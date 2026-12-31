# Archbase Agent for Cursor

Configure project architecture from chat, inspect the active patterns and rules, review violations and plan migrations. The agent uses the same Go auditor as `arc verify` and asks for confirmation in Cursor before each write.

## Start with one local project

1. Search for **Archbase Agent** in Cursor's plugin marketplace. If it is absent, use **Ctrl + Shift + P → Open Customize → Plugins → Browse Marketplace → Add Marketplace → Import from GitHub**, enter `https://github.com/EnzoCaetano015/Archbase`, select **Scope: User**, then **Import → Personal → Archbase Agent → Install**. The public marketplace listing is not currently approved. If repository import fails, use the [release ZIP and matching checksum](https://github.com/EnzoCaetano015/Archbase/releases/latest). Follow the [installation guide](https://github.com/EnzoCaetano015/Archbase/blob/main/docs/cursor-agent.md) for extraction and connection steps.
2. Ensure Node.js 22 or later and `tar` are available. Linux is the official platform. Windows and macOS are unsigned previews. The optional pre-push guard requires Git.
3. Open **Customize → MCPs** and check that `archbase-agent` is connected. The server can start before a project is selected. Choose one local folder in **Open Workspace** and ask “Show the patterns and rules available for this project.”

Try “Configure this project with Archbase” or “Verify this project and explain the violations.” To plan a migration, ask for a comparison with a target pattern and rule. Review the diff and the project path in the confirmation form before approving a change. After switching projects, request a new preview.

## Runtime and permissions

The launcher downloads the pinned `arc` archive from the official Archbase GitHub release on first use. It verifies the SHA-256 and executable version and caches both files under `~/.archbase-cursor/`. Subsequent runs work offline. A separate CLI installation is unnecessary.

The server reads local project files for architecture analysis and exposes results to the Cursor agent. Project writes and optional Git hook installation require an explicit, single-use approval. The guard runs locally on push. To skip it for one push, set `ARCHBASE_SKIP_VERIFY=1` for that command.

Set `ARCHBASE_WATCH=0` in the Cursor process environment and restart Cursor to disable background checks and hooks. To uninstall, remove the guard first if installed, then remove the plugin. Keep `.archbase/` to preserve the project's configuration.

[Usage and troubleshooting](https://github.com/EnzoCaetano015/Archbase/blob/main/docs/cursor-agent.md) · [Source and license](https://github.com/EnzoCaetano015/Archbase)
