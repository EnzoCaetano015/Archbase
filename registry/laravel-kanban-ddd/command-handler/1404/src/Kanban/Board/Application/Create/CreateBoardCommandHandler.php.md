```php
<?php
declare(strict_types=1);
namespace Example\Kanban\Board\Application\Create;

use Example\Kanban\Board\Domain\{Board,BoardRepository};
final class CreateBoardCommand {public function __construct(public readonly string $id,public readonly string $name){}}
final class CreateBoardCommandHandler {
 public function __construct(private BoardRepository $boards){}
 public function __invoke(CreateBoardCommand $command):void{$this->boards->save(Board::create($command->id,$command->name));}
}
```
