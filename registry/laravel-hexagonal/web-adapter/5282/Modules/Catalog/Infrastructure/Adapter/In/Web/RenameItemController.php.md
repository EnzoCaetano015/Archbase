```php
<?php
declare(strict_types=1);
namespace Modules\Catalog\Infrastructure\Adapter\In\Web;

use Illuminate\Http\{Request,Response};
use Modules\Catalog\Application\Port\In\{RenameItem,RenameItemUseCase};
final class RenameItemController {
 public function __invoke(string $id,Request $request,RenameItemUseCase $useCase):Response{$data=$request->validate(['name'=>'required|string|max:200']);$useCase->rename(new RenameItem($id,$data['name']));return new Response(null,204);}
}
```
