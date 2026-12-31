```php
<?php
declare(strict_types=1);
namespace Example\Backoffice\Courses\Application;

use Example\Mooc\Courses\Domain\CourseCreated;
interface CourseProjection {public function upsert(string $id,string $name):void;}
final class OnCourseCreated {
 public function __construct(private CourseProjection $projection){}
 public function __invoke(CourseCreated $event):void{$this->projection->upsert($event->id,$event->name);}
}
```
