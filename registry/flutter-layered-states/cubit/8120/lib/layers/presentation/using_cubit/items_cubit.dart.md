```dart
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../domain/entity/item.dart';
import '../../domain/usecase/get_items.dart';
class ItemsState {
  final List<Item> items;
  final bool loading;
  final Object? error;
  const ItemsState({this.items = const [], this.loading = false, this.error});
}
class ItemsCubit extends Cubit<ItemsState> {
  final GetItems getItems;
  ItemsCubit(this.getItems) : super(const ItemsState());
  Future<void> load() async {
    if (state.loading || isClosed) return;
    emit(ItemsState(items: state.items, loading: true));
    try {
      final items = await getItems();
      if (!isClosed) emit(ItemsState(items: List.unmodifiable(items)));
    } catch (failure) {
      if (!isClosed) emit(ItemsState(items: state.items, error: failure));
    }
  }
}
```
