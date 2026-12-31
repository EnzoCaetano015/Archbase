```dart
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../domain/entity/item.dart';
import '../../domain/usecase/get_items.dart';
enum ItemsStatus { initial, loading, ready, failed }
class ItemsState {
  final ItemsStatus status;
  final List<Item> items;
  const ItemsState(this.status, [this.items = const []]);
}
class LoadItems {}
class ItemsBloc extends Bloc<LoadItems, ItemsState> {
  ItemsBloc(GetItems getItems) : super(const ItemsState(ItemsStatus.initial)) {
    on<LoadItems>((event, emit) async {
      if (state.status == ItemsStatus.loading) return;
      emit(const ItemsState(ItemsStatus.loading));
      try {
        final items = await getItems();
        if (!emit.isDone) emit(ItemsState(ItemsStatus.ready, items));
      } catch (_) {
        if (!emit.isDone) emit(const ItemsState(ItemsStatus.failed));
      }
    });
  }
}
```
