```swift
import SwiftUI
struct ItemListView: View {
  @StateObject private var model: ItemListViewModel
  init(model: ItemListViewModel) { _model = StateObject(wrappedValue: model) }
  var body: some View {
    Group {
      if model.loading { ProgressView("Loading") }
      else if model.failed { Text("Unable to load items.") }
      else { List(model.items) { Text($0.title) } }
    }.task { await model.load() }
  }
}
```
