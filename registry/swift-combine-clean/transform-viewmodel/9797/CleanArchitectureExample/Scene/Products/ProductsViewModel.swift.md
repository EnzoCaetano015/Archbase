```swift
import Combine
import Foundation
final class CancelBag { var subscriptions = Set<AnyCancellable>() }
final class ProductsViewModel {
  enum State { case loading, ready([Product]), failed }
  struct Input { let load: AnyPublisher<Void, Never> }
  @Published private(set) var state: State = .ready([])
  private let getProducts: GetProducts
  init(getProducts: GetProducts) { self.getProducts = getProducts }
  func transform(_ input: Input, cancelBag: CancelBag) {
    input.load
      .map { [getProducts] in
        getProducts().map(State.ready)
          .catch { _ in Just(State.failed) }
          .prepend(State.loading).eraseToAnyPublisher()
      }
      .switchToLatest()
      .receive(on: DispatchQueue.main)
      .sink { [weak self] in self?.state = $0 }
      .store(in: &cancelBag.subscriptions)
  }
}
```
