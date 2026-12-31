```swift
import Combine
protocol ProductGateway { func products() -> AnyPublisher<[Product], Error> }
struct GetProducts {
  let gateway: any ProductGateway
  func callAsFunction() -> AnyPublisher<[Product], Error> { gateway.products() }
}
```
