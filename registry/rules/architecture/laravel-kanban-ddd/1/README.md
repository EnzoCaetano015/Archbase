# Laravel Kanban bounded-context DDD

A Laravel host under apps with bounded contexts under src/Kanban, command handlers, domain events and Eloquent adapters.

This variant belongs only to `laravel-ddd-example-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `src/Kanban/Board/Domain/Board.php`
- `src/Kanban/Board/Application/Create/CreateBoardCommandHandler.php`
- `src/Kanban/Board/Infrastructure/Eloquent/BoardModel.php`
- `apps/kanban-api/app/Providers/BoardServiceProvider.php`

## Distinctions and adaptations

Keeps apps/kanban-api separate from src/Kanban. Reduced samples record events and invoke handlers directly rather than installing a command bus. Reconstitution does not record creation events. Infrastructure uses a query-builder mapping instead of reproducing the Eloquent model. No database schema or subscriber delivery mechanism is installed.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
