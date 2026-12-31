```dart
import 'package:flutter/material.dart';
import 'package:hooks_riverpod/hooks_riverpod.dart';
import '../providers/items_notifier.dart';
class ItemsScreen extends ConsumerWidget {
  const ItemsScreen({super.key});
  @override
  Widget build(BuildContext context, WidgetRef ref) => ref.watch(itemsProvider).when(
    loading: () => const Center(child: CircularProgressIndicator()),
    error: (_, __) => const Center(child: Text('Unable to load items.')),
    data: (items) => ListView(children: [
      for (final item in items) ListTile(title: Text(item.title)),
    ]),
  );
}
```
