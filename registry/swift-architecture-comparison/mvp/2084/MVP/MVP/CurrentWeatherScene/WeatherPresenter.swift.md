```swift
@MainActor protocol WeatherView: AnyObject { func display(_ temperature: String) }
@MainActor
final class WeatherPresenter {
  weak var view: (any WeatherView)?
  func present(_ weather: Weather) { view?.display("\(weather.temperature)") }
}
```
