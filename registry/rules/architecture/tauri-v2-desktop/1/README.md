# Tauri v2 typed desktop commands

A Rust library composition root, command modules, shared serializable types and Specta command bindings.

This variant belongs only to `tauri-default-app-desktop-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `src-tauri/Cargo.toml`
- `src-tauri/src/lib.rs`
- `src-tauri/src/commands/preferences.rs`
- `src-tauri/src/bindings.rs`

## Distinctions and adaptations

Preserves the Tauri 2 library entrypoint, commands/types split and tauri-specta command collection. The reduced preference command operates on managed memory rather than disk, credentials or provider APIs. Specta versions are reference-specific; capabilities, generated bindings and frontend implementation must be supplied by a consuming application.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
