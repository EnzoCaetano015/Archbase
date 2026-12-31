# R minimal targets analysis

An explicit targets DAG separating tracked input files, analysis helpers and report rendering.

This variant belongs only to `targets-minimal-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `_targets.R`
- `_targets_packages.R`
- `R/functions.R`

## Distinctions and adaptations

Preserves the minimal graph and helper layout. Finite numeric analysis replaces air-quality data; report templates remain consumer-owned. Training branches, cloud setup and schedulers from the Keras variant are deliberately absent.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
