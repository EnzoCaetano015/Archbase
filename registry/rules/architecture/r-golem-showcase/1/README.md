# R golem legacy-module showcase

A minimal golem package pairing namespaced UI with legacy callModule server functions.

This variant belongs only to `GolemShowcase-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `R/run_app.R`
- `R/app_ui.R`
- `R/mod_Hello_World.R`
- `R/utils_Hello_World.R`

## Distinctions and adaptations

Keeps the small golem and legacy callModule convention as its own variant. Unlike the NHS example it has no nested download modules or design-system helpers. The utility accepts an injected generator for deterministic testing without global RNG mutation.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
