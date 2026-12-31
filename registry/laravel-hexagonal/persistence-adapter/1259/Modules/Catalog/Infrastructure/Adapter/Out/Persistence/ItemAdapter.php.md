```php
<?php
declare(strict_types=1);
namespace Modules\Catalog\Infrastructure\Adapter\Out\Persistence;

use Modules\Catalog\Application\Port\Out\ItemStorage;
use Modules\Catalog\Domain\Entities\Item;
use Illuminate\Database\DatabaseManager;
final class ItemAdapter implements ItemStorage {
 public function __construct(private DatabaseManager $db){}
 public function load(string $id):Item{$row=$this->db->table('items')->where('id',$id)->first();if($row===null){throw new \OutOfBoundsException('Missing item');}return new Item($row->id,$row->name);}
 public function save(Item $item):void{$this->db->table('items')->where('id',$item->id)->update(['name'=>$item->name()]);}
}
```
