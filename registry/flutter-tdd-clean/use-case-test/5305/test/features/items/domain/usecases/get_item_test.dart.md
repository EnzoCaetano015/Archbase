```dart
import 'package:dartz/dartz.dart';
import 'package:flutter_test/flutter_test.dart';
import '../../../../../lib/features/items/domain/repositories/item_repository.dart';
import '../../../../../lib/features/items/domain/usecases/get_item.dart';
class FakeRepository implements ItemRepository {
  int calls = 0;
  @override
  Future<Either<Failure, Item>> get(int id) async { calls++; return Right(Item(id)); }
}
void main() {
  test('invalid input does not call persistence', () async {
    final repository = FakeRepository();
    final result = await GetItem(repository)(-1);
    expect(result.isLeft(), isTrue);
    expect(repository.calls, 0);
  });
}
```
