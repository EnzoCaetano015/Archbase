```dart
import 'package:dartz/dartz.dart';
import '../repositories/item_repository.dart';
class GetItem {
  final ItemRepository repository;
  const GetItem(this.repository);
  Future<Either<Failure, Item>> call(int id) async {
    if (id < 0) return const Left(Failure('invalid-input'));
    return repository.get(id);
  }
}
```
