# Laravel app-layer DDD

Application DTOs and use cases, domain entities and repositories, and mapped infrastructure inside app.

This variant belongs only to `laravel-domain-driven-design-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `app/Domain/User/Entities/User.php`
- `app/Domain/User/Repositories/UserRepositoryInterface.php`
- `app/Application/User/UseCases/CreateUserHandler.php`
- `app/Infrastructure/Persistence/Eloquent/Mappers/EloquentUserMapper.php`

## Distinctions and adaptations

Keeps app/Application, app/Domain and app/Infrastructure rather than src contexts or Modules ports. The item example replaces authentication and accounting workflows. Its explicit mapper retains the separation of ORM records from domain objects; framework providers must supply repository bindings.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
