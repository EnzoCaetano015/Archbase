```php
<?php
declare(strict_types=1);
namespace Example\Mooc\Courses\Domain;
interface CourseRepository {public function save(Course $course):void;public function find(string $id):?Course;}
```
