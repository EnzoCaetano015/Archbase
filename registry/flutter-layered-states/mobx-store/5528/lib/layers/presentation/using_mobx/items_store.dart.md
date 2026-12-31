```dart
import 'package:mobx/mobx.dart';
import '../../domain/entity/item.dart';
import '../../domain/usecase/get_items.dart';
part 'items_store.g.dart';
class ItemsStore = ItemsStoreBase with _$ItemsStore;
abstract class ItemsStoreBase with Store {
  final GetItems getItems;
  ItemsStoreBase(this.getItems);
  @observable
  ObservableList<Item> items = ObservableList<Item>();
  @observable
  bool loading = false;
  @action
  Future<void> load() async {
    if (loading) return;
    loading = true;
    try { items = ObservableList.of(await getItems()); }
    finally { loading = false; }
  }
}
```
