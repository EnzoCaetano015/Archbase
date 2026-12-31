```swift
import Foundation
struct Weather: Sendable { let temperature: Double }
protocol WeatherLoading: Sendable { func load(city: String) async throws -> Weather }
```
