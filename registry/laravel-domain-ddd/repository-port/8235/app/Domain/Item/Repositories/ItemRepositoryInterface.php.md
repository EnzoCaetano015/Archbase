```php
<?php
declare(strict_types=1);
namespace App\Domain\Item\Repositories;

use App\Domain\Item\Entities\Item;
interface ItemRepositoryInterface {public function save(Item $item):Item;}
```
