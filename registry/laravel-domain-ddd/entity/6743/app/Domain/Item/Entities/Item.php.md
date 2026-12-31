```php
<?php
declare(strict_types=1);
namespace App\Domain\Item\Entities;

final class Item {
 public function __construct(public readonly string $id,public readonly string $name){if(trim($name)===''){throw new \InvalidArgumentException('Name required');}}
}
```
