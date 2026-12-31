```dart
import 'package:get/get.dart';
import 'data/services/item_service.dart';
import 'controllers/items_view_model.dart';
import 'actions/items_actions.dart';
class ItemsBindings extends Bindings {
  final ItemService service;
  ItemsBindings(this.service);
  @override
  void dependencies() {
    Get.lazyPut<ItemsViewModel>(() => ItemsViewModel(service));
    Get.lazyPut<ItemsActions>(() => ItemsActions(Get.find<ItemsViewModel>()));
  }
}
```
