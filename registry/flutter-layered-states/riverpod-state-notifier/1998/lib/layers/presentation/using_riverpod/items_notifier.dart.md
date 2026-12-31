```dart
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../../domain/entity/item.dart';
import '../../domain/usecase/get_items.dart';
class ItemsNotifier extends StateNotifier<AsyncValue<List<Item>>> {
  final GetItems getItems;
  ItemsNotifier(this.getItems) : super(const AsyncValue.loading());
  Future<void> load() async {
    final result = await AsyncValue.guard(getItems.call);
    if (mounted) state = result;
  }
}
```
