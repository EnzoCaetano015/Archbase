# PHP action-bus DDD

Run-style application actions, domain repositories and an infrastructure action-bus transaction boundary.

This variant belongs only to `ddd-example-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `src/Application/Actions/CreateUserAction.php`
- `src/Application/ActionBus.php`
- `src/Domain/Model/User/User.php`
- `src/Infrastructure/Bus/Tactician/Middlewares/PdoTransactionMiddleware.php`

## Distinctions and adaptations

Preserves Application/Actions, Domain/Model and Infrastructure/Bus with run-style actions. Recorded creation data replaces the singleton publisher; the transaction wrapper demonstrates middleware ownership without Tactician, metrics or an event-store implementation. Modern PHP types replace legacy docblock properties.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
