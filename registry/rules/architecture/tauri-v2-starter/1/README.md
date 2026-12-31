# Tauri v2 desktop lifecycle starter

Managed dirty state, explicit close confirmation, command modules and window-event lifecycle handling.

This variant belongs only to `tauri-app-starter-kit-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `src-tauri/src/lib.rs`
- `src-tauri/src/commands.rs`
- `src-tauri/src/windows.rs`
- `src-tauri/src/autosave.rs`

## Distinctions and adaptations

Preserves the starter focus on window lifecycle and unsaved changes. The sample excludes plugin installation, auto-update, autostart, shell commands, telemetry and crash reporting. It avoids the reference blocking dialog receive inside async commands. Saving, dirty-state transitions and confirmation must be completed by the consuming frontend.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
