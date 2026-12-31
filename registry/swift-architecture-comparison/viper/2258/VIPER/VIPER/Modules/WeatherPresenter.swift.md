```swift
@MainActor protocol WeatherViewing: AnyObject { func show(_ value: String) }
@MainActor protocol WeatherInteracting: AnyObject { func search(_ city: String) }
@MainActor protocol WeatherRouting: AnyObject { func close() }
@MainActor
final class WeatherPresenter {
  weak var view: (any WeatherViewing)?
  let interactor: any WeatherInteracting
  let router: any WeatherRouting
  init(interactor: any WeatherInteracting, router: any WeatherRouting) {
    self.interactor = interactor; self.router = router
  }
  func search(_ city: String) { interactor.search(city) }
  func received(_ value: Double) { view?.show("\(value)") }
}
```
