```swift
import Combine
import Foundation
struct NetworkProductGateway: ProductGateway {
  let session: URLSession
  let endpoint: URL
  func products() -> AnyPublisher<[Product], Error> {
    session.dataTaskPublisher(for: endpoint)
      .tryMap { result -> Data in
        guard let response = result.response as? HTTPURLResponse,
              (200..<300).contains(response.statusCode) else { throw URLError(.badServerResponse) }
        return result.data
      }
      .decode(type: [Product].self, decoder: JSONDecoder())
      .eraseToAnyPublisher()
  }
}
```
