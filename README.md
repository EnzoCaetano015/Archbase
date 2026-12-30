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
  <a href="https://ai.lounge.ai/@enzocaetano015/archbase"><img src="https://lounge.ai/api/badge/enzocaetano015" alt=ArchBase on AI Lounge" height="28"></a>
</p>

Archbase is an open-source Go CLI (`arc`) for sharing code patterns and architecture rules with developers and AI coding agents.

- **Patterns** define how a type of code is structured.
- **Rules** define paths, responsibilities, and dependency constraints.
- **Scopes** select the active pattern for each part of a project.

The built-in catalog works offline. Local patterns can be customized, rules share central documents indexed by Cursor, GitHub Copilot, Claude, and `AGENTS.md`, and compatible agents can inspect project context through read-only MCP tools.

## Quick start

Install on Linux (official distribution):

```bash
curl -fsSL https://archbase.caetanodev.com/install.sh | sh
```

Open a new terminal, then run these commands from your project directory:

```bash
arc
arc version
arc update --check
arc add next/page@1234 .
arc resolve src/pages/Home.tsx
arc inspect next/page@1234
arc rules add architecture/next-modular@1 --format agents
arc remove architecture/next-modular@1
```

Running `arc` in an interactive terminal opens a full-screen application with the silver ARCHBASE wordmark. Browse and search patterns and rules, inspect long documents, and use forms to install, create, export, or remove managed rules. Press `Ctrl+P` for the command palette and `Esc` to go back. See the [terminal UI guide](docs/terminal-ui.md) for navigation and shortcuts.

Direct commands still work in your shell, with formatted help, tables, and readable sections. Use `arc --plain` to keep the welcome screen instead of opening the application, or `arc --plain <command>` for the original text output. Redirected output stays plain automatically. `TERM=dumb` disables the UI and rich formatting; a non-empty `NO_COLOR` disables colors while keeping interactive navigation. Use `arc --help` for the full command reference.

`arc add` and `arc create` use the current directory as the project root; pass `--project-root <path>` to choose another. All scopes live in the single root `.archbase/scopes.yaml`, with independent pattern copies in `.archbase/patterns/<scope-name>/<pattern-name>`. Examples such as `Example.tsx.md` contain typed Markdown code blocks, keeping reference code out of project compiler inputs. `arc resolve` selects the most specific scope even when the target file does not exist yet. Use its printed root to locate and edit examples. See [workspace layout](docs/workspace.md).

`arc remove <rule-id>` removes that rule's central document, references in all activated agent indices, and managed legacy exports. `arc remove --all` removes every Archbase-managed rule export in the project while preserving patterns, scopes, unrelated files, and external agent instructions.

macOS and Windows are available as **unsigned previews**. See the [installation guide](docs/installation.md) for requirements, manual installation, and removal.

Already installed? Run `arc update` to install the latest stable release, or `arc update --check` to check without changing files. Downloads are checksum-verified and the executable is replaced in its current location, without touching your projects or PATH. Older binaries that do not recognize `update` need one installer reinstall with force; see [updating the CLI](docs/installation.md#updating-an-installed-cli).

Rules live once in `.archbase/rules`. Use `--format agents|claude|cursor|copilot` to activate a native entry point; later additions synchronize every activated format. Index updates preserve framework/user instructions. Identical documents are reused; changed owned documents require `--overwrite`.

## Archbase Skills

Agent workflows complement the open-source CLI, rules and patterns:

| Skill | Purpose | Availability |
| --- | --- | --- |
| [Architecture Starter](https://agensi.io/skills/archbase-architecture-starter) | Initial orientation and evidence-based next steps | Published · Free / MIT |
| [Next.js Architecture Auditor](https://agensi.io/skills/archbase-next-js-architecture-auditor) | Next.js App Router boundaries and architecture reports | Published · US$9 one-time |
| [React Auditor](https://agensi.io/skills/archbase-react-architecture-auditor) | React/Vite and Tailwind modular architecture | Published · US$9 one-time |
| [NestJS Auditor](https://agensi.io/skills/archbase-nestjs-architecture-auditor) | NestJS modules, services and Prisma boundaries | Published · US$9 one-time |
| [Flutter Auditor](https://agensi.io/skills/archbase-flutter-architecture-auditor) | Flutter Provider pages, services and state ownership | Published · US$9 one-time |
| [Spring Boot Auditor](https://agensi.io/skills/archbase-spring-boot-architecture-auditor) | Spring layered/JPA or reactive Mongo architecture | Published · US$9 one-time |
| [.NET Auditor](https://agensi.io/skills/archbase-net-architecture-auditor) | .NET layers, EF Core and project references | Published · US$9 one-time |
| [FastAPI Auditor](https://agensi.io/skills/archbase-fastapi-architecture-auditor) | FastAPI routers, services, repositories and schemas | Published · US$9 one-time |
| [Astro Auditor](https://agensi.io/skills/archbase-astro-architecture-auditor) | Astro pages, collections, layouts and hydration | Published · US$9 one-time |
| [Refactoring & Migration Planner](https://agensi.io/skills/archbase-refactoring-migration-planner) | Incremental migration plans; initial Next.js scope | Published · US$15 one-time |
| [PR Architecture Guard](https://agensi.io/skills/archbase-pr-architecture-guard) | BASE/HEAD architecture review without posting or edits | Published · US$15 one-time |

Explore [Archbase Skills](https://archbase.caetanodev.com/skills/) and the
[workflow guide](docs/premium-skills.md). All eleven listings are published on
Agensi (verified November 4, 2026). The CLI, MCP, official catalog, core fixes
and Starter remain public/MIT; installation and documentation stay freely accessible.

## Documentation

The free [Architecture Starter skill](docs/skills.md) helps agents explain a
project's architecture and suggest applicable conventions, with or without `arc`.
It remains MIT licensed alongside the CLI, MCP, patterns and official rules.

| Guide | Contents |
| --- | --- |
| [Installation](docs/installation.md) | Installers, supported platforms, checksums, and uninstall. |
| [Getting started](docs/getting-started.md) | Complete workflow with patterns, customization, rules, and MCP. |
| [Terminal UI](docs/terminal-ui.md) | Interactive navigation, forms, long documents, and plain output. |
| [Concepts](docs/concepts.md) | Patterns, nested scopes, resolution, and local customization. |
| [Registry](docs/registry.md) | Pattern catalog, public Git sources, caching, and validation. |
| [Architecture rules](docs/rules.md) | Shared rules and synchronized indices for AGENTS, Claude, Cursor, and Copilot. |
| [MCP](docs/mcp.md) | Read-only tools, client configuration, and project boundaries. |
| [Archbase Agent for Cursor](docs/cursor-agent.md) | Local plugin packaging, reviewed changes, verification, migration and Git guard. |
| [Doctor](docs/doctor.md) | Offline, read-only configuration diagnostics, JSON results and exit codes; available in source and releases that include the command. |
| [Verify and migrate](docs/verify.md) | Architecture checks, coverage, local history and migration planning with `arc verify` and `arc migrate plan`. |
| [Schemas](docs/schemas.md) | Public YAML contracts and versioning. |
| [Development](docs/development.md) | Build, validation, contributions, and release workflow. |
| [Contributing](CONTRIBUTING.md) | Set up a clone and run the contributor checks. |
| [Code signing](docs/code-signing-policy.md) | Current signing status and release integrity policy. |
| [Privacy](docs/privacy.md) | Network access and local data. |

## License and maintainer

[MIT License](LICENSE). Maintained by [Enzo Caetano](https://github.com/EnzoCaetano015). Archbase does not collect telemetry or personal data.

Download published versions from [GitHub Releases](https://github.com/EnzoCaetano015/Archbase/releases/latest).
