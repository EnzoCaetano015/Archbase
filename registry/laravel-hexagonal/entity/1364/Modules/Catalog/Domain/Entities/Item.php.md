```php
<?php
declare(strict_types=1);
namespace Modules\Catalog\Domain\Entities;

final class Item {
 public function __construct(public readonly string $id,private string $name){}
 public function rename(string $name):void{if(trim($name)===''){throw new \InvalidArgumentException('Name required');}$this->name=$name;}
 public function name():string{return $this->name;}
}
```
