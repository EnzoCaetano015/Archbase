```dart
import '../repositories/item_repository.dart';
class ListItems {
  final ItemRepository items;
  const ListItems(this.items);
  Future<List<Item>> call() => items.list();
}
```
