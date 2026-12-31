```swift
import Foundation
protocol ItemService: Sendable { func items() async throws -> [Item] }
actor DefaultItemService: ItemService {
  let api: RestAPI
  let endpoint: URL
  init(api: RestAPI, endpoint: URL) { self.api = api; self.endpoint = endpoint }
  func items() async throws -> [Item] { try await api.load([Item].self, from: endpoint) }
}
```
