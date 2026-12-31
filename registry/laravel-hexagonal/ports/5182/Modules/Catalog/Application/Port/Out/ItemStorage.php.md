```php
<?php
declare(strict_types=1);
namespace Modules\Catalog\Application\Port\Out;

use Modules\Catalog\Domain\Entities\Item;
interface ItemStorage {public function load(string $id):Item;public function save(Item $item):void;}
```
