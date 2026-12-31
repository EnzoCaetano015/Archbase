```swift
import UIKit
@MainActor
final class ItemsRouter: ItemsRouting {
  weak var host: UIViewController?
  let makeDetail: () -> UIViewController
  init(makeDetail: @escaping () -> UIViewController) { self.makeDetail = makeDetail }
  func showDetail() { host?.navigationController?.pushViewController(makeDetail(), animated: true) }
}
```
