```swift
import UIKit
@MainActor
final class WeatherController: UIViewController {
  let service: any WeatherLoading
  private var task: Task<Void, Never>?
  init(service: any WeatherLoading) { self.service = service; super.init(nibName: nil, bundle: nil) }
  required init?(coder: NSCoder) { nil }
  func search(city: String) {
    task?.cancel()
    task = Task { [weak self, service] in
      do { let weather = try await service.load(city: city); try Task.checkCancellation(); self?.title = "\(weather.temperature)" }
      catch is CancellationError {}
      catch { self?.title = "Unable to load" }
    }
  }
  deinit { task?.cancel() }
}
```
