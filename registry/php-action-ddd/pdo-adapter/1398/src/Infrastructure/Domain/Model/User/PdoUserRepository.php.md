```php
<?php
declare(strict_types=1);
namespace Example\Infrastructure\Domain\Model\User;

use Example\Domain\Model\User\{User,UserRepository};
final class PdoUserRepository implements UserRepository {
 public function __construct(private \PDO $pdo){}
 public function save(User $user):void{$q=$this->pdo->prepare('INSERT INTO users (id,email) VALUES (:id,:email)');$q->execute(['id'=>$user->id,'email'=>$user->email]);}
}
```
