```dart
import 'package:dartz/dartz.dart';
import '../../domain/repositories/item_repository.dart';
abstract interface class Sources {
  Future<bool> get connected;
  Future<Item> remote(int id);
  Future<Item?> cached(int id);
  Future<void> save(Item item);
}
class ItemRepositoryImpl implements ItemRepository {
  final Sources sources;
  ItemRepositoryImpl(this.sources);
  @override
  Future<Either<Failure, Item>> get(int id) async {
    try {
      if (await sources.connected) {
        final item = await sources.remote(id);
        await sources.save(item);
        return Right(item);
      }
      final item = await sources.cached(id);
      return item == null ? const Left(Failure('cache-miss')) : Right(item);
    } catch (_) { return const Left(Failure('source-failure')); }
  }
}
```
