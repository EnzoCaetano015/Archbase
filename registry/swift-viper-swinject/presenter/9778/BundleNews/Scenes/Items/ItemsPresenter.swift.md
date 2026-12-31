```swift
@MainActor
final class ItemsPresenter: ItemsPresenting {
  weak var view: (any ItemsViewing)?
  func present(_ items: [Item]) { view?.display(items.map(\.title)) }
  func presentFailure() { view?.displayFailure() }
}
```
