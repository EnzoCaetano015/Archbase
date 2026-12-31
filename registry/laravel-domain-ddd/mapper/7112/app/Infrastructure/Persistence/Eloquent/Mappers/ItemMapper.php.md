```php
<?php
declare(strict_types=1);
namespace App\Infrastructure\Persistence\Eloquent\Mappers;

use App\Domain\Item\Entities\Item;
final class ItemMapper {public static function toDomain(object $record):Item{return new Item((string)$record->id,$record->name);}}
```
