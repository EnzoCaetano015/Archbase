```swift
import Foundation
struct RestAPI: Sendable {
  let session: URLSession
  func load<T: Decodable & Sendable>(_ type: T.Type, from url: URL) async throws -> T {
    let (data, response) = try await session.data(from: url)
    guard let http = response as? HTTPURLResponse, (200..<300).contains(http.statusCode) else {
      throw URLError(.badServerResponse)
    }
    return try JSONDecoder().decode(type, from: data)
  }
}
```
