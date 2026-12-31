```php
<?php
declare(strict_types=1);
namespace Example\Infrastructure\Bus;

final class TransactionMiddleware {
 public function __construct(private \PDO $pdo){}
 public function execute(callable $next):mixed{
  if($this->pdo->inTransaction()){throw new \LogicException('Nested transaction policy required');}
  $this->pdo->beginTransaction();
  try{$result=$next();$this->pdo->commit();return $result;}
  catch(\Throwable $error){if($this->pdo->inTransaction()){$this->pdo->rollBack();}throw $error;}
 }
}
```
