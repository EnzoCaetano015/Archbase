```php
<?php
declare(strict_types=1);
namespace Example\Application\Actions;

use Example\Domain\Model\User\{User,UserRepository};
final class CreateUserActionRequest {public function __construct(public readonly string $id,public readonly string $email){}}
final class CreateUserAction {
 public function __construct(private UserRepository $users){}
 public function run(CreateUserActionRequest $request):User{$user=User::create($request->id,$request->email);$this->users->save($user);return $user;}
}
```
