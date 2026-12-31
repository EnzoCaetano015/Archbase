# Swift Composable Architecture features

Reducer-owned observable state and actions, dependency-driven cancellable effects, Store views and TestStore behavior checks.

This variant belongs only to `swift-composable-architecture-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `Examples/CaseStudies/SwiftUICaseStudies/01-GettingStarted-Counter.swift`
- `Examples/CaseStudies/SwiftUICaseStudies/03-Effects-Cancellation.swift`
- `Sources/ComposableArchitecture/Store.swift`

## Distinctions and adaptations

This ZIP is the TCA library plus examples. Patterns derive from its feature examples, not a copied framework implementation. Counter and loading features are independent reduced demonstrations. Dependency macros, SwiftUI, TCA versions and plugin setup belong to the consumer; no macro expansion or native build is claimed.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
