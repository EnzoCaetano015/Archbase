# Swift VIPER Swinject scene assembly

Scene contracts, interactor, presenter, router and Swinject assembly with a weak view boundary.

This variant belongs only to `viper-swinject-sample-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `BundleNews/Scenes/MainPage/MainPage/BundleMainInteractor.swift`
- `BundleNews/Scenes/MainPage/MainPage/BundleMainPresenter.swift`
- `BundleNews/Scenes/MainPage/MainPage/BundleMainRouter.swift`
- `BundleNews/DI/Scenes/BundleMainAssembly.swift`

## Distinctions and adaptations

Retains the source VIPER/Swinject roles and scene assembly. Samples replace product workflows and nib loading with a reduced programmatic controller, explicit protocols and async loading. Missing registrations fail at composition; no force-unwrapped dependency or concrete view reference is required in the presenter.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
