```swift
import Swinject
import UIKit
@MainActor
final class ItemsViewController: UIViewController, ItemsViewing {
  var interactor: (any ItemsInteracting)?
  var presenter: (any ItemsPresenting)?
  var router: (any ItemsRouting)?
  override func viewDidLoad() { super.viewDidLoad(); interactor?.load() }
  func display(_ titles: [String]) { title = "\(titles.count) items" }
  func displayFailure() { title = "Unable to load" }
}
final class ItemsAssembly: Assembly {
  func assemble(container: Container) {
    container.register(ItemsViewController.self) { resolver in
      // Resolve UIKit scenes only on MainActor; assert this at the sync DI boundary.
      MainActor.assumeIsolated {
      guard let service = resolver.resolve((any ItemLoading).self) else {
        preconditionFailure("Register ItemLoading at app composition.")
      }
      let view = ItemsViewController()
      let presenter = ItemsPresenter()
      let interactor = ItemsInteractor(service: service)
      let router = ItemsRouter { UIViewController() }
      view.interactor = interactor; view.presenter = presenter; view.router = router
      interactor.presenter = presenter; presenter.view = view; router.host = view
      return view
      }
    }
  }
}
```
