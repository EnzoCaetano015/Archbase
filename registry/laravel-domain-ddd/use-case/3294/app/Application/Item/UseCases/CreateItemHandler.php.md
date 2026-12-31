```php
<?php
declare(strict_types=1);
namespace App\Application\Item\UseCases;

use App\Domain\Item\Entities\Item;
use App\Domain\Item\Repositories\ItemRepositoryInterface;
final class CreateItemDTO {public function __construct(public readonly string $id,public readonly string $name){}}
final class CreateItemHandler {
 public function __construct(private ItemRepositoryInterface $items){}
 public function handle(CreateItemDTO $dto):Item{return $this->items->save(new Item($dto->id,$dto->name));}
}
```
