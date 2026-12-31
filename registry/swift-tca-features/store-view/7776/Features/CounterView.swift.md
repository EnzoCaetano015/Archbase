```swift
import ComposableArchitecture
import SwiftUI
struct CounterView: View {
  let store: StoreOf<Counter>
  var body: some View {
    HStack {
      Button("Decrement") { store.send(.decrement) }
      Text("\(store.count)")
      Button("Increment") { store.send(.increment) }
    }
  }
}
```
