```swift
import ComposableArchitecture
@Reducer
struct ItemsFeature {
  @ObservableState
  struct State: Equatable {
    var items: [String] = []
    var loading = false
    var failed = false
  }
  enum Action { case load, cancel, response(Result<[String], any Error>) }
  enum CancelID { case request }
  @Dependency(\.itemsClient) var client
  var body: some Reducer<State, Action> {
    Reduce { state, action in
      switch action {
      case .load:
        state.loading = true
        state.failed = false
        return .run { send in
          do { await send(.response(.success(try await client.fetch()))) }
          catch is CancellationError {}
          catch { await send(.response(.failure(error))) }
        }.cancellable(id: CancelID.request, cancelInFlight: true)
      case .cancel:
        state.loading = false
        return .cancel(id: CancelID.request)
      case .response(.success(let items)):
        state.loading = false
        state.items = items
        return .none
      case .response(.failure):
        state.loading = false
        state.failed = true
        return .none
      }
    }
  }
}
```
