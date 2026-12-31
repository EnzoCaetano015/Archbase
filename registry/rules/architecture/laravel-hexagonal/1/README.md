# Laravel modular hexagonal ports

Module-local domain entities, inbound/outbound application ports and infrastructure adapters.

This variant belongs only to `laravel-hexagonal-architecture-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `Modules/Account/Application/Port/In/SendMoneyUseCase.php`
- `Modules/Account/Application/Port/Out/LoadAccountPort.php`
- `Modules/Account/Application/Services/SendMoneyService.php`
- `Modules/Account/Infrastructure/Adapter/Out/Persistence/AccountPersistenceAdapter.php`

## Distinctions and adaptations

Preserves Modules, Application/Port/In, Port/Out and Infrastructure/Adapter/In and Out. Item renaming replaces source financial transfer rules. The example is not a concurrency, transaction or lock implementation for account transfers; module providers must bind the illustrated ports.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
