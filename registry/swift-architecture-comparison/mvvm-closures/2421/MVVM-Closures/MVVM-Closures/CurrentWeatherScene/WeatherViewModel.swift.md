```swift
@MainActor
final class WeatherViewModel {
  var didChange: ((String) -> Void)?
  private(set) var value = "" { didSet { didChange?(value) } }
  func accept(_ weather: Weather) { value = "\(weather.temperature)" }
}
```
