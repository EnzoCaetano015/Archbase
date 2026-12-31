```swift
import ComposableArchitecture
struct ItemsClient: Sendable {
  var fetch: @Sendable () async throws -> [String]
}
extension ItemsClient: DependencyKey {
  static let liveValue = Self(fetch: { throw ClientError.unconfigured })
  static let testValue = Self(fetch: { [] })
}
enum ClientError: Error { case unconfigured }
extension DependencyValues {
  var itemsClient: ItemsClient {
    get { self[ItemsClient.self] }
    set { self[ItemsClient.self] = newValue }
  }
}
```
