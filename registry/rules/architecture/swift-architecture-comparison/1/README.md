# Swift iOS architecture comparison

Eight independent weather-scene demonstrations: MVC, MVP, closure MVVM, subject MVVM, RxSwift MVVM, Reactor, RxFeedback and VIPER.

This variant belongs only to `iOS-architecture-examples-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `MVC/MVC/CurrentWeatherScene/CurrentWeatherVC.swift`
- `MVP/MVP/CurrentWeatherScene/CurrentWeatherVM.swift`
- `MVVM-Closures/MVVM-Closures/CurrentWeatherScene/CurrentWeatherVM.swift`
- `MVVM-Subjects-Observables/MVVM-Subjects-Observables/CurrentWeatherScene/CurrentWeatherVM.swift`
- `MVVM-RxSwift/MVVM-RxSwift/CurrentWeatherScene/CurrentWeatherVM.swift`
- `Reactor/Reactor/CurrentWeatherScene/CurrentWeatherReactor.swift`
- `RxFeedback-MVC/RxFeedback-MVC/CurrentWeatherScene/CurrentWeatherVC.swift`
- `VIPER/VIPER/Modules/CityWeatherPresenter.swift`

## Distinctions and adaptations

This ZIP is a comparison collection, not one app with eight combined layers. Each demonstration stays in its own original top-level directory. Samples expose state/binding contracts, not weather providers or real API keys. Async/await is used only in the imperative reduced examples; Rx examples retain observable inputs and disposal. Feedback and VIPER samples are reduced role cores and require their own composition.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
