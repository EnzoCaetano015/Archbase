# R packaged Shiny, targets and Quarto

Packaged Shiny modules coordinated with analysis contracts, config-driven targets generation and report rendering.

This variant belongs only to `demo-r-package-shiny-quarto-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `R/mod_analysis.R`
- `R/aab-classes.R`
- `R/pipeline.R`
- `R/quarto.R`
- `R/run_app.R`

## Distinctions and adaptations

Retains the package/module/server boundaries and separate pipeline/report entrypoints. A numeric data-frame contract replaces the S4 business objects; templates and extensions are consumer inputs. The reduced pipeline generator validates file configuration and never executes the generated graph on import.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
