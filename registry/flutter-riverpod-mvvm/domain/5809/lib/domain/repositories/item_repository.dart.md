```dart
class Item {
  final String title;
  const Item(this.title);
}
abstract interface class ItemRepository {
  Future<List<Item>> list();
}
```
