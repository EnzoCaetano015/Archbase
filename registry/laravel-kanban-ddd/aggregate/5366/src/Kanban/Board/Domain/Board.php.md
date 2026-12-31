```php
<?php
declare(strict_types=1);
namespace Example\Kanban\Board\Domain;

final class Board {
 private array $events=[];
 public function __construct(public readonly string $id,public readonly string $name){
  if(trim($name)===''){throw new \InvalidArgumentException('Name required');}
 }
 public static function create(string $id,string $name):self{
  $board=new self($id,$name);$board->events[]=['event'=>'board.created','id'=>$id];return $board;
 }
 public function pullEvents():array{$events=$this->events;$this->events=[];return $events;}
}
```
