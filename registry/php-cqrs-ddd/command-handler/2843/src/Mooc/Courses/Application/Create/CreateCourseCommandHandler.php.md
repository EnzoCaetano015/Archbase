```php
<?php
declare(strict_types=1);
namespace Example\Mooc\Courses\Application\Create;

use Example\Mooc\Courses\Domain\{Course,CourseRepository};
final class CreateCourseCommand {public function __construct(public readonly string $id,public readonly string $name){}}
final class CreateCourseCommandHandler {
 public function __construct(private CourseRepository $courses){}
 public function __invoke(CreateCourseCommand $command):void{$this->courses->save(Course::create($command->id,$command->name));}
}
```
