# Go feature-local clean architecture

Feature-local entities, role-sized ports, application DTOs and versioned HTTP delivery under internal/app.

This variant belongs only to `golang-clean-architecture-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `internal/app/users/entities/users.go`
- `internal/app/users/repository.go`
- `internal/app/users/usecase/sign_up_uc.go`
- `internal/app/users/delivery/http/v1/handlers.go`

## Distinctions and adaptations

Preserves narrow capability interfaces and feature-local boundaries, including a location for architecture tests. The sample registers an item rather than copying authentication, password hashing, observability or generated mocks. Echo delivery is illustrated with a standard-library handler so framework details remain external.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
