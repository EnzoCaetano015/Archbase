```swift
import Combine
import Foundation
@MainActor
final class ItemListViewModel: ObservableObject {
  @Published private(set) var items: [Item] = []
  @Published private(set) var loading = false
  @Published private(set) var failed = false
  private let service: any ItemService
  init(service: any ItemService) { self.service = service }
  func load() async {
    guard !loading else { return }
    loading = true
    failed = false
    defer { loading = false }
    do {
      let result = try await service.items()
      try Task.checkCancellation()
      items = result
    } catch is CancellationError {}
    catch { failed = true }
  }
}
```
