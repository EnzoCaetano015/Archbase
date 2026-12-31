```php
<?php
declare(strict_types=1);
namespace Modules\Catalog\Application\Port\In;

final class RenameItem {public function __construct(public readonly string $id,public readonly string $name){}}
interface RenameItemUseCase {public function rename(RenameItem $command):void;}
```
