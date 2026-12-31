```swift
struct WeatherState {
  var requestedCity: String?
  var temperature: Double?
  enum Event { case search(String), received(Double) }
  static func reduce(_ state: Self, _ event: Event) -> Self {
    var next = state
    switch event {
    case .search(let city): next.requestedCity = city
    case .received(let value): next.temperature = value; next.requestedCity = nil
    }
    return next
  }
}
```
