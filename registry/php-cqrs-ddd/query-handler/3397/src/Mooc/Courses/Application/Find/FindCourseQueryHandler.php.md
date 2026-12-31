```php
<?php
declare(strict_types=1);
namespace Example\Mooc\Courses\Application\Find;

use Example\Mooc\Courses\Domain\CourseRepository;
final class FindCourseQuery {public function __construct(public readonly string $id){}}
final class CourseResponse {public function __construct(public readonly string $id,public readonly string $name){}}
final class FindCourseQueryHandler {
 public function __construct(private CourseRepository $courses){}
 public function __invoke(FindCourseQuery $query):?CourseResponse{$course=$this->courses->find($query->id);return $course===null?null:new CourseResponse($course->id,$course->name());}
}
```
