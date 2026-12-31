# Go RealWorld interactor and adapters

Domain types and uc interactor contracts implemented by separately named implem adapters.

This variant belongs only to `go-realworld-clean-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `domain/article.go`
- `uc/INTERACTOR.go`
- `uc/HANDLER.go`
- `uc/articleGet.go`
- `implem/memory.articleRW/readWriter.go`

## Distinctions and adaptations

Preserves domain/uc/implem and the central interactor rather than feature-local use cases. The sample keeps article reader contracts, an interactor and a synchronized memory adapter; Gin, JWT, password storage, global logging and full RealWorld workflows are not reproduced.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
