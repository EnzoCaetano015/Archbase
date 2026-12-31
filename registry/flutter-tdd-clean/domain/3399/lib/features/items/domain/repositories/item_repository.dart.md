```dart
import 'package:dartz/dartz.dart';
class Item { final int id; const Item(this.id); }
class Failure { final String kind; const Failure(this.kind); }
abstract interface class ItemRepository {
  Future<Either<Failure, Item>> get(int id);
}
```
