```php
<?php
declare(strict_types=1);
namespace Modules\Catalog\Application\Services;

use Modules\Catalog\Application\Port\In\{RenameItem,RenameItemUseCase};
use Modules\Catalog\Application\Port\Out\ItemStorage;
final class RenameItemService implements RenameItemUseCase {
 public function __construct(private ItemStorage $items){}
 public function rename(RenameItem $command):void{$item=$this->items->load($command->id);$item->rename($command->name);$this->items->save($item);}
}
```
