# Swift Combine clean Input/Output MVVM

Domain use-case protocols, data gateways and transform-style view models with cancellation ownership.

This variant belongs only to `CleanArchitecture-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `CleanArchitecture/Sources/CleanArchitecture/ViewModel.swift`
- `CleanArchitecture/Sources/CleanArchitecture/CancelBag.swift`
- `CleanArchitectureExample/Domain/UseCases/Product/GetProducts.swift`
- `CleanArchitectureExample/Data/Gateways/ProductGateway.swift`

## Distinctions and adaptations

Represents the archive Combine transform/Input/Output design rather than treating its generic package as an application template. Samples retain Scene/Domain/Data separation and replace the package helpers with a minimal cancellation bag. UIKit wiring demonstrates one binding per controller lifetime; the archive also supports SwiftUI.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
