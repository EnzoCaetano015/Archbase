```php
<?php
declare(strict_types=1);
namespace Example\Host\Http\Controllers;

use Illuminate\Http\{Request,JsonResponse};
use Example\Kanban\Board\Application\Create\{CreateBoardCommand,CreateBoardCommandHandler};
final class CreateBoardController {
 public function __invoke(Request $request,CreateBoardCommandHandler $handler):JsonResponse{
  $data=$request->validate(['id'=>'required|uuid','name'=>'required|string|max:200']);
  $handler(new CreateBoardCommand($data['id'],$data['name']));return new JsonResponse(null,201);
 }
}
```
