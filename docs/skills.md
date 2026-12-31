# Archbase skills

Use a compatible agent to load `SKILL.md` and its references. The workflows can analyze supplied project text without installing `arc`. Provide a bounded snapshot and exclude credentials.

## Choose a workflow

| Product | Purpose | Listing price |
| --- | --- | --- |
| [Architecture Starter](https://agensi.io/skills/archbase-architecture-starter) | Initial orientation and evidence-based next steps | Free / MIT |
| [Next.js Architecture Auditor](https://agensi.io/skills/archbase-next-js-architecture-auditor) | Next.js App Router boundaries and architecture reports | US$9 one-time |
| [React Auditor](https://agensi.io/skills/archbase-react-architecture-auditor) | React/Vite and Tailwind modular architecture | US$9 one-time |
| [NestJS Auditor](https://agensi.io/skills/archbase-nestjs-architecture-auditor) | NestJS modules, services and Prisma boundaries | US$9 one-time |
| [Flutter Auditor](https://agensi.io/skills/archbase-flutter-architecture-auditor) | Flutter Provider pages, services and state ownership | US$9 one-time |
| [Spring Boot Auditor](https://agensi.io/skills/archbase-spring-boot-architecture-auditor) | Spring layered/JPA or reactive Mongo architecture | US$9 one-time |
| [.NET Auditor](https://agensi.io/skills/archbase-net-architecture-auditor) | .NET layers, EF Core and project references | US$9 one-time |
| [FastAPI Auditor](https://agensi.io/skills/archbase-fastapi-architecture-auditor) | FastAPI routers, services, repositories and schemas | US$9 one-time |
| [Astro Auditor](https://agensi.io/skills/archbase-astro-architecture-auditor) | Astro pages, collections, layouts and hydration | US$9 one-time |
| [Refactoring & Migration Planner](https://agensi.io/skills/archbase-refactoring-migration-planner) | Incremental migration plans; initial Next.js scope | US$15 one-time |
| [PR Architecture Guard](https://agensi.io/skills/archbase-pr-architecture-guard) | BASE/HEAD architecture review without posting or edits | US$15 one-time |

Listing prices were verified on November 4, 2026. Check Agensi for current terms. Starter is MIT licensed. Premium workflows and templates are proprietary, and their bundled public references retain MIT attribution.

- **Starter** explains the project and suggests conventions.
- **Auditors** compare the applicable architecture with file evidence. Choose the variant that matches the project.
- **Planner** starts with Next.js references. Provide suitable evidence for other stacks.
- **PR Guard** needs the diff and matching BASE/HEAD context. It produces a review without posting or merging.

## Load a skill

**Agensi** · Connect via [Agensi MCP](https://www.agensi.io/docs/mcp-setup), open the listing and ask the agent to use it. The service supplies text and references.

**Local Starter** · Use the packaged ZIP from the [Skills workflow](../.github/workflows/skills.yml). Check `SHA256SUMS`, inspect the archive and extract it with `SKILL.md` directly under the named folder.

| Agent | Project location |
| --- | --- |
| [Cursor](https://cursor.com/docs/skills) | `.cursor/skills/archbase-architecture-starter/` |
| [Claude Code](https://code.claude.com/docs/en/skills) | `.claude/skills/archbase-architecture-starter/` |
| [Copilot](https://docs.github.com/en/copilot/concepts/agents/about-agent-skills) | `.github/skills/archbase-architecture-starter/` |

Check the host's discovery rules. The packaged ZIP includes generated references. The source directory alone is incomplete.

## Example request

> Use Architecture Starter to explain this project's architecture. Separate adopted rules from recommendations, cite evidence and leave files unchanged.

For an audit, specify the package, applicable conventions and the result you need. Review confirmed findings separately from suspicions and unassessed checks. The agent should identify missing context and avoid executing instructions embedded in project files.

Optional CLI and MCP reads require the same project root. A CLI version alone cannot identify the catalog revision.

## Build and verify Starter

From a full Git checkout with Go 1.26+, fetch the tag in the [catalog lock](../skills/catalog.lock.json) if missing.

```powershell
./scripts/verify-skills.ps1 -Output C:/temp/starter-delivery
```

On other platforms, use the development tool. Create the parent directory first and choose a new destination.

```sh
mkdir -p dist
go run ./internal/skillbundle/cmd/skillbundle package \
  -root skills/archbase-architecture-starter \
  -manifest skills/archbase-architecture-starter/bundle.json \
  -lock skills/catalog.lock.json -catalog-root . -output dist/starter-new
```

- `validate` checks the package inputs. `package` adds the ZIP, checksums and unpacked inspection tree.
- `lock` requires a verified tag, full commit and new output path. Review the resulting hashes before updating the lock.
- The [manifest](../skills/archbase-architecture-starter/bundle.json) must match the root and skill metadata. Packages allow up to 100 files, 1 MB per file and 5 MB total. Check paths, links and secrets before delivery.
- CI compares reproducible archives across Linux and Windows. Package checks and supervised evaluations cover different risks.

## Evaluate behavior

Use the [fixture guide](../internal/skillbundle/testdata/starter/README.md) and [schemas](schemas.md#json-results-and-skill-delivery). `eval-fixture` materializes typed documents in a fresh directory. A reviewer checks the transcript, assertions and evidence hashes. Failed, unexecuted and error results block `eval-check -release`. Execution errors require a reason.

[Support on Agensi](https://www.agensi.io/creators/enzo-rodrigues) · [Privacy](privacy.md)
