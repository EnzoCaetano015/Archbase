```php
<?php
declare(strict_types=1);
namespace Example\Kanban\Board\Infrastructure\Eloquent;

use Example\Kanban\Board\Domain\{Board,BoardRepository as Port};
use Illuminate\Database\DatabaseManager;
final class BoardRepository implements Port {
 public function __construct(private DatabaseManager $db){}
 public function save(Board $board):void{$this->db->table('boards')->updateOrInsert(['id'=>$board->id],['name'=>$board->name]);}
}
```
