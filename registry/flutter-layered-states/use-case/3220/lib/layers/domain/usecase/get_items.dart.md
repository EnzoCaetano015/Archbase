```dart
import '../entity/item.dart';
import '../repository/item_repository.dart';
class GetItems {
  final ItemRepository repository;
  const GetItems(this.repository);
  Future<List<Item>> call() => repository.getItems();
}
```
