```dart
import 'package:flutter/widgets.dart';
import '../../../core/presentation/actions/action_presenter.dart';
import '../controllers/items_view_model.dart';
class ItemsActions extends ActionPresenter {
  final ItemsViewModel viewModel;
  ItemsActions(this.viewModel);
  Future<void> refresh(BuildContext context, void Function(bool) loading,
      void Function(String) failure) =>
    run(context, viewModel.load, onLoading: loading, onFailure: failure);
}
```
