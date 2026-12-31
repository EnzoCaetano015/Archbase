```dart
import 'package:hooks_riverpod/hooks_riverpod.dart';
import '../../../../domain/repositories/item_repository.dart';
import '../../../../domain/use_cases/list_items.dart';
final repositoryProvider = Provider<ItemRepository>((ref) {
  throw UnimplementedError('Override the repository at application composition.');
});
final itemsProvider = AsyncNotifierProvider<ItemsNotifier, List<Item>>(ItemsNotifier.new);
class ItemsNotifier extends AsyncNotifier<List<Item>> {
  @override
  Future<List<Item>> build() => ListItems(ref.watch(repositoryProvider))();
}
```
