```swift
import Combine
import UIKit
final class ProductsViewController: UIViewController {
  let viewModel: ProductsViewModel
  private let load = PassthroughSubject<Void, Never>()
  private let cancelBag = CancelBag()
  init(viewModel: ProductsViewModel) {
    self.viewModel = viewModel
    super.init(nibName: nil, bundle: nil)
  }
  required init?(coder: NSCoder) { nil }
  override func viewDidLoad() {
    super.viewDidLoad()
    viewModel.transform(.init(load: load.eraseToAnyPublisher()), cancelBag: cancelBag)
    viewModel.$state.sink { [weak self] state in
      switch state {
      case .loading: self?.title = "Loading"
      case .ready(let products): self?.title = "\(products.count) products"
      case .failed: self?.title = "Unable to load"
      }
    }.store(in: &cancelBag.subscriptions)
    load.send(())
  }
}
```
