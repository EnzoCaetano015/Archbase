```swift
import ReactorKit
import RxSwift
final class WeatherReactor: Reactor {
  enum Action { case received(Double) }
  enum Mutation { case temperature(Double) }
  struct State { var temperature: Double? }
  let initialState = State()
  func mutate(action: Action) -> Observable<Mutation> {
    switch action { case .received(let value): return .just(.temperature(value)) }
  }
  func reduce(state: State, mutation: Mutation) -> State {
    var next = state
    switch mutation { case .temperature(let value): next.temperature = value }
    return next
  }
}
```
