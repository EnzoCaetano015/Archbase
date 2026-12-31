# Archbase documentation

For a first project, start with [installation](installation.md) and the [Next.js walkthrough](getting-started.md).

## Set up a project

| Goal | Guide |
| --- | --- |
| Install, update or remove `arc` | [Installation](installation.md) |
| Try a local pattern and export a rule | [Getting started](getting-started.md) |
| Browse catalogs and review changes with the keyboard | [Terminal UI](terminal-ui.md) |
| Understand scope selection and edit an example | [Workspace](workspace.md) |
| Find patterns or configure a Git catalog | [Registry](registry.md) |
| Share rules with AGENTS, Claude, Copilot or Cursor | [Rules](rules.md) |

## Check a project

| Question | Command | Guide |
| --- | --- | --- |
| Is the configuration valid? | `arc doctor` | [Diagnostics](doctor.md) |
| Which files violate an executable check? | `arc verify --list` | [Verification](verify.md) |
| Why did a scan evaluate zero files? | `arc verify --debug` | [Applicability](verify.md#when-no-files-are-evaluated) |
| What would a migration involve? | `arc migrate plan` | [Migration](verify.md#migration) |

## Connect an agent

| Use case | Guide |
| --- | --- |
| Read project context over stdio | [MCP](mcp.md) |
| Review and approve changes in Cursor | [Cursor Agent](cursor-agent.md) |
| Explain, audit or plan with a skill | [Skills](skills.md) |

## Contribute

[Development](development.md) · [Schemas](schemas.md) · [Contributing](../CONTRIBUTING.md) · [Privacy](privacy.md) · [Release integrity](code-signing-policy.md)
