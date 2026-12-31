```php
<?php
declare(strict_types=1);
namespace Example\Mooc\Courses\Infrastructure;

use Example\Mooc\Courses\Domain\{Course,CourseRepository};
final class PdoCourseRepository implements CourseRepository {
 public function __construct(private \PDO $pdo){}
 public function save(Course $course):void{$q=$this->pdo->prepare('INSERT INTO courses (id,name) VALUES (:id,:name)');$q->execute(['id'=>$course->id,'name'=>$course->name()]);}
 public function find(string $id):?Course{$q=$this->pdo->prepare('SELECT id,name FROM courses WHERE id=:id');$q->execute(['id'=>$id]);$row=$q->fetch(\PDO::FETCH_ASSOC);return $row===false?null:new Course($row['id'],$row['name']);}
}
```
