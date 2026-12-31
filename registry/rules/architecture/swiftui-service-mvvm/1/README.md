# SwiftUI actor-service MVVM

Decodable models, typed REST loading, actor services and MainActor ObservableObject feature view models.

This variant belongs only to `SwiftUICleanArchitecture-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `SwiftUICleanArchitecture/Model/Article.swift`
- `SwiftUICleanArchitecture/Service/ArticleService.swift`
- `SwiftUICleanArchitecture/Module/ArticleList/ArticleListViewModel.swift`
- `SwiftUICleanArchitecture/Network/RestAPI.swift`

## Distinctions and adaptations

Retains Module/Model/Service/Network organization and async actor service. Explicit initializer injection replaces the reference property-wrapper resolver. A single typed REST capability replaces provider endpoints and Codable defaults. Cancellation is propagated and UI updates remain on MainActor.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
