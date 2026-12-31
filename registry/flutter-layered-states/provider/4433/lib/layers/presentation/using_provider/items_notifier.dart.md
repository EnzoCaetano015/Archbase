```dart
import 'package:flutter/foundation.dart';
import '../../domain/entity/item.dart';
import '../../domain/usecase/get_items.dart';
class ItemsNotifier extends ChangeNotifier {
  final GetItems getItems;
  List<Item> items = const [];
  bool loading = false;
  bool _disposed = false;
  Object? error;
  ItemsNotifier(this.getItems);
  Future<void> load() async {
    if (loading || _disposed) return;
    loading = true; error = null; notifyListeners();
    try { final result = await getItems(); if (!_disposed) items = result; }
    catch (failure) { if (!_disposed) error = failure; }
    finally { loading = false; if (!_disposed) notifyListeners(); }
  }
  @override
  void dispose() { _disposed = true; super.dispose(); }
}
```
