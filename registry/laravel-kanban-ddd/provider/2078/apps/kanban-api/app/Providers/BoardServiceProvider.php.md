```php
<?php
declare(strict_types=1);
namespace Example\Host\Providers;

use Illuminate\Support\ServiceProvider;
use Example\Kanban\Board\Domain\BoardRepository;
use Example\Kanban\Board\Infrastructure\Eloquent\BoardRepository as EloquentRepository;
final class BoardServiceProvider extends ServiceProvider {
 public function register():void{$this->app->bind(BoardRepository::class,EloquentRepository::class);}
}
```
