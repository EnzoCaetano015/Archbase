```dart
import 'package:flutter/widgets.dart';
class ActionPresenter {
  Future<void> run(BuildContext context, Future<void> Function() action, {
    required void Function(bool) onLoading,
    required void Function(String) onFailure,
  }) async {
    if (!context.mounted) return;
    onLoading(true);
    try { await action(); }
    catch (_) { if (context.mounted) onFailure('Operation failed.'); }
    finally { if (context.mounted) onLoading(false); }
  }
}
```
