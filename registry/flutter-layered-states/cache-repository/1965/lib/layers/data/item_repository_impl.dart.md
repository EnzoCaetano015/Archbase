```dart
import '../domain/entity/item.dart';
import '../domain/repository/item_repository.dart';
abstract interface class ItemApi { Future<List<Item>> load(); }
abstract interface class ItemCache {
  Future<List<Item>?> read();
  Future<void> write(List<Item> items);
}
class ItemRepositoryImpl implements ItemRepository {
  final ItemApi api;
  final ItemCache cache;
  ItemRepositoryImpl(this.api, this.cache);
  @override
  Future<List<Item>> getItems() async {
    final cached = await cache.read();
    if (cached != null) return cached;
    final items = await api.load();
    await cache.write(items);
    return items;
  }
}
```
