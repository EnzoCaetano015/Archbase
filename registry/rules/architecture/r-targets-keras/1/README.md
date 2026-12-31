# R targets branched Keras training

A targets DAG branching over hyperparameters with training-only preprocessing and model file artifacts.

This variant belongs only to `targets-keras-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `_targets.R`
- `R/functions.R`
- `run.R`
- `setup/local.R`

## Distinctions and adaptations

Keeps parameter branches, preprocessing and training artifacts distinct from the minimal graph. The example uses the uploaded legacy keras API and one illustrative epoch, not a trained production model. No TensorFlow, Python environment, data, cloud setup or worker scheduler is installed. Preprocessing fits training rows only.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
