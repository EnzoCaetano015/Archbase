# R golem accessible dashboard modules

A packaged dashboard with moduleServer modules, accessible UI helpers and nested download modules.

This variant belongs only to `nhsbsaShinyR-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `R/mod_chart_example.R`
- `R/nhs_card.R`
- `R/mod_nhs_download.R`
- `R/run_app.R`

## Distinctions and adaptations

Keeps modern moduleServer composition, accessibility-oriented components and downloads. Branding, NHS assets, datasets and Highcharter styling are omitted. The reduced base-graphics chart exposes module boundaries; actual accessibility still requires browser and assistive-technology testing.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
