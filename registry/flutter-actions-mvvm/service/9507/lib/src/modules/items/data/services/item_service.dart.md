```dart
class Item {
  final String name;
  const Item(this.name);
}
abstract interface class ItemService { Future<List<Item>> load(); }
```
