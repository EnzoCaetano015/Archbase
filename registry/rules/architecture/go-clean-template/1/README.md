# Go multi-transport clean template

Internal entities, repository contracts, feature use cases, transport controllers and application composition.

This variant belongs only to `go-clean-template-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `cmd/app/main.go`
- `internal/app/app.go`
- `internal/repo/contracts.go`
- `internal/usecase/translation/translation.go`
- `internal/controller/restapi/router.go`

## Distinctions and adaptations

Preserves the internal/entity, internal/repo, internal/usecase, internal/controller and internal/app layout and the distinction between persistent and web API adapters. A standard-library REST boundary and composition sample replace framework/broker boilerplate. AMQP, NATS and gRPC locations remain rule boundaries without copying generated protocol files or claiming operational transports.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
