```dart
import 'package:get/get.dart';
import '../data/services/item_service.dart';
class ItemsViewModel extends GetxController {
  final ItemService service;
  final items = <Item>[].obs;
  bool _closed = false;
  ItemsViewModel(this.service);
  Future<void> load() async {
    final result = await service.load();
    if (!_closed) items.assignAll(result);
  }
  @override
  void onClose() { _closed = true; super.onClose(); }
}
```
