```dart
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../domain/usecases/get_item.dart';
import '../../domain/repositories/item_repository.dart';
class LoadItem { final int id; const LoadItem(this.id); }
class ItemState {
  final bool loading;
  final Item? item;
  final Failure? failure;
  const ItemState({this.loading = false, this.item, this.failure});
}
class ItemsBloc extends Bloc<LoadItem, ItemState> {
  ItemsBloc(GetItem getItem) : super(const ItemState()) {
    on<LoadItem>((event, emit) async {
      if (state.loading) return;
      emit(const ItemState(loading: true));
      final result = await getItem(event.id);
      if (emit.isDone) return;
      emit(result.fold((failure) => ItemState(failure: failure),
                       (item) => ItemState(item: item)));
    });
  }
}
```
