# Rust Tauri project generator

A Rust scaffolding CLI with version selection, parsed template manifests, rendering plans and explicit file writes.

This variant belongs only to `create-tauri-app-dev.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `src/args.rs`
- `src/manifest.rs`
- `src/template.rs`
- `templates/_base_/src-tauri/src/main.rs.lte`

## Distinctions and adaptations

This ZIP is the create-tauri-app generator, not a desktop application. Its variant represents argument/version selection, manifest parsing, planning and file emission. Embedded frontend templates are evidence only; no generated application, package-manager process, downloads or dependency setup is installed. Samples deliberately omit force-overwrite behavior and require existing destination parent directories.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
