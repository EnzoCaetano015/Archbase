```dart
import '../../domain/repositories/item_repository.dart';
abstract interface class ItemSource { Future<List<String>> titles(); }
class ItemRepositoryImpl implements ItemRepository {
  final ItemSource source;
  ItemRepositoryImpl(this.source);
  @override
  Future<List<Item>> list() async => (await source.titles()).map(Item.new).toList();
}
```
