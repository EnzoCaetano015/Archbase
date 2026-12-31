<p align="center">
  <img src="./docs/img/logo_without_background.png" alt="Archbase — Architecture and Code Standards">
</p>

<h1 align="center">Archbase</h1>

<p align="center">
  <strong>Architecture that AI coding agents can actually follow.</strong>
</p>

<p align="center">
  <a href="https://github.com/EnzoCaetano015/Archbase/releases/latest"><img src="https://img.shields.io/github/v/release/EnzoCaetano015/Archbase?logo=github" alt="Latest stable release"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/github/license/EnzoCaetano015/Archbase" alt="MIT license"></a>
  <a href="https://www.agensi.io/creators/enzo-rodrigues"><img src="https://img.shields.io/badge/Agensi-11%20published%20skills-147d5a" alt="Archbase skills on Agensi"></a>
  <a href="https://hub.xerj.org/contributors/EnzoCaetano015"><img src="https://hub.xerj.org/contributors/EnzoCaetano015/badge.svg" alt="XERJ Corpus Hub contributor"></a>
  <a href="https://toolindex.net/tools/archbase"><img src="https://img.shields.io/badge/Tool%20Index-Archbase-238636?labelColor=555" alt="Archbase on Tool Index"></a>
</p>

<p align="center">
  <a href="https://ai.lounge.ai/@enzocaetano015/archbase"><img src="https://lounge.ai/api/badge/enzocaetano015" alt="Archbase on AI Lounge" height="28"></a>
</p>

Archbase is an open-source Go CLI (`arc`) for sharing code patterns and architecture rules with developers and AI coding agents.

- **Patterns** define how a type of code is structured.
- **Rules** define paths, responsibilities, and dependency constraints.
- **Scopes** select the active pattern for each part of a project.

The built-in catalog works offline. Local patterns can be customized, rules share central documents indexed by Cursor, GitHub Copilot, Claude, and `AGENTS.md`, and compatible agents can inspect project context through read-only MCP tools.

## Quick start

Linux is the official distribution channel. For macOS and Windows unsigned previews, see [installation](docs/installation.md).

```sh
curl -fsSL https://archbase.caetanodev.com/install.sh | sh
```

Open a new terminal and run these commands from your project root.

```sh
arc version
arc add next/page@1234 .
arc resolve src/pages/Home.tsx
arc rules add architecture/next-modular@1 --format agents
```

Run `arc` for the [interactive UI](docs/terminal-ui.md) or `arc --help` for CLI options. For an existing installation, run `arc update --check` and see [updating the CLI](docs/installation.md#updating-an-installed-cli).

## Documentation

| Goal | Guide |
| --- | --- |
| Set up a project | [Next.js walkthrough](docs/getting-started.md) |
| Choose and customize a pattern | [Registry](docs/registry.md) · [Workspace and scopes](docs/workspace.md) |
| Share instructions | [Rules](docs/rules.md) · [Read-only MCP](docs/mcp.md) · [Cursor Agent](docs/cursor-agent.md) |
| Diagnose or verify | [Doctor](docs/doctor.md) · [Verification and migration](docs/verify.md) |
| Use agent workflows | [Skills](docs/skills.md) · [Agensi listings](https://www.agensi.io/creators/enzo-rodrigues) |
| Contribute | [Contributing](CONTRIBUTING.md) · [Development](docs/development.md) |
| Review policies | [Privacy](docs/privacy.md) · [Code signing](docs/code-signing-policy.md) |

[Browse all guides](docs/README.md) · [Documentation portal](https://archbase.caetanodev.com/docs/introduction)

## License and maintainer

[MIT License](LICENSE). Maintained by [Enzo Caetano](https://github.com/EnzoCaetano015). Archbase does not collect telemetry or personal data.

Download published versions from [GitHub Releases](https://github.com/EnzoCaetano015/Archbase/releases/latest).
