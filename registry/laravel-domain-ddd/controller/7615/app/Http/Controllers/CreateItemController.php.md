```php
<?php
declare(strict_types=1);
namespace App\Http\Controllers;

use Illuminate\Http\{Request,JsonResponse};
use App\Application\Item\UseCases\{CreateItemDTO,CreateItemHandler};
final class CreateItemController {
 public function __invoke(Request $request,CreateItemHandler $handler):JsonResponse{$data=$request->validate(['id'=>'required|uuid','name'=>'required|string|max:200']);$item=$handler->handle(new CreateItemDTO($data['id'],$data['name']));return new JsonResponse(['id'=>$item->id,'name'=>$item->name],201);}
}
```
