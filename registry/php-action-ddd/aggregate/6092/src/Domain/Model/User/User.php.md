```php
<?php
declare(strict_types=1);
namespace Example\Domain\Model\User;

final class User {
 private array $events=[];
 private function __construct(public readonly string $id,public readonly string $email){}
 public static function create(string $id,string $email):self{if(!filter_var($email,FILTER_VALIDATE_EMAIL)){throw new \InvalidArgumentException('Invalid email');}$user=new self($id,$email);$user->events[]=['event'=>'user.created','id'=>$id];return $user;}
 public static function restore(string $id,string $email):self{return new self($id,$email);}
 public function pullEvents():array{$events=$this->events;$this->events=[];return $events;}
}
```
