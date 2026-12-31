# Go book API clean layers

Entity and application-owned repository ports with use-case packages, outer handlers and versioned persistence adapters.

This variant belongs only to `go-clean-architecture-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `examples/book-rest-api/entity/book.go`
- `examples/book-rest-api/app/repository/book.go`
- `examples/book-rest-api/app/usecase/book_page/implement.go`
- `examples/book-rest-api/handler/handler.go`

## Distinctions and adaptations

Preserves the entity/app/handler/repository layout of the book example rather than replacing it with internal feature packages. Samples use standard net/http instead of reproducing framework glue, add context propagation, and reduce search/sort workflows to a single read. The video example in the same ZIP is supporting evidence, not another variant.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
