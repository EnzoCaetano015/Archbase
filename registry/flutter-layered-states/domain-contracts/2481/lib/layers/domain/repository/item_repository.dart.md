```dart
import '../entity/item.dart';
abstract interface class ItemRepository {
  Future<List<Item>> getItems();
}
```
