```swift
import Foundation
@MainActor
final class ItemsInteractor: ItemsInteracting {
  let service: any ItemLoading
  weak var presenter: (any ItemsPresenting)?
  private var task: Task<Void, Never>?
  init(service: any ItemLoading) { self.service = service }
  func load() {
    task?.cancel()
    task = Task { [weak self, service] in
      do {
        let items = try await service.load()
        try Task.checkCancellation()
        self?.presenter?.present(items)
      } catch is CancellationError {}
      catch { self?.presenter?.presentFailure() }
    }
  }
  deinit { task?.cancel() }
}
```
