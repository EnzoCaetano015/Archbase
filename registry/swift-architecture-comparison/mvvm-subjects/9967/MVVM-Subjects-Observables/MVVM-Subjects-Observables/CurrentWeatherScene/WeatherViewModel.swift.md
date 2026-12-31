```swift
import RxSwift
import RxCocoa
final class WeatherViewModel {
  let city = PublishSubject<String>()
  let temperature: Observable<String>
  init(fetch: @escaping (String) -> Observable<Double>) {
    temperature = city.distinctUntilChanged().flatMapLatest { name in
      fetch(name).map { "\($0)" }.catchAndReturn("Unable to load")
    }.share(replay: 1, scope: .whileConnected)
  }
}
```
