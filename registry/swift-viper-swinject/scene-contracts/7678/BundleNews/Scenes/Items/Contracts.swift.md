```swift
import Foundation
struct Item: Sendable { let title: String }
protocol ItemLoading: Sendable { func load() async throws -> [Item] }
@MainActor protocol ItemsViewing: AnyObject { func display(_ titles: [String]); func displayFailure() }
@MainActor protocol ItemsPresenting: AnyObject { func present(_ items: [Item]); func presentFailure() }
@MainActor protocol ItemsInteracting: AnyObject { func load() }
@MainActor protocol ItemsRouting: AnyObject { func showDetail() }
```
