```dart
import 'package:flutter/foundation.dart';
import 'package:get_it/get_it.dart';
import '../../domain/entity/item.dart';
import '../../domain/usecase/get_items.dart';
class ItemsController extends ValueNotifier<List<Item>> {
  final GetItems getItems;
  bool _disposed = false;
  ItemsController(this.getItems) : super(const []);
  Future<void> load() async {
    final items = await getItems();
    if (!_disposed) value = items;
  }
  @override
  void dispose() { _disposed = true; super.dispose(); }
}
void registerItems(GetIt scope, GetItems useCase) {
  scope.registerFactory<ItemsController>(() => ItemsController(useCase));
}
```
