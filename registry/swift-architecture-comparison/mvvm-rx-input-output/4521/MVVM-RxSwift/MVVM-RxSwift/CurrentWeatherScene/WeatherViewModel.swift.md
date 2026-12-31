```swift
import RxSwift
struct WeatherViewModel {
  struct Input { let city: Observable<String> }
  struct Output { let temperature: Observable<String> }
  let fetch: (String) -> Observable<Double>
  func transform(_ input: Input) -> Output {
    Output(temperature: input.city.distinctUntilChanged().flatMapLatest { city in
      fetch(city).map { "\($0)" }.catchAndReturn("Unable to load")
    })
  }
}
```
