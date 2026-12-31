# Tauri v1 backend-model IPC

A Tauri 1 binary with typed IPC parameter/response contracts and backend model-controller state.

This variant belongs only to `rust-desktop-app-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `src-tauri/Cargo.toml`
- `src-tauri/src/main.rs`
- `src-tauri/src/ctx.rs`
- `src-tauri/src/ipc/project.rs`
- `src-tauri/src/model/bmc_base.rs`

## Distinctions and adaptations

Preserves the Tauri 1 binary, ipc and model organization. Explicit managed state replaces AppHandle-to-Ctx lookup and a synchronized memory store replaces the historical SurrealDB beta adapter. The response envelope is reduced and must be adapted to existing clients; this is neither a Tauri 2 migration nor durable persistence.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
