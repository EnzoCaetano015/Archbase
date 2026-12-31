```swift
import ComposableArchitecture
import XCTest
@MainActor
final class CounterTests: XCTestCase {
  func testIncrement() async {
    let store = TestStore(initialState: Counter.State()) { Counter() }
    await store.send(.increment) { $0.count = 1 }
  }
}
```
