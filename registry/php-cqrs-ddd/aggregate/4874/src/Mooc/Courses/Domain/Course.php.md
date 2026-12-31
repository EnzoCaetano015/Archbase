```php
<?php
declare(strict_types=1);
namespace Example\Mooc\Courses\Domain;

final class CourseCreated {public function __construct(public readonly string $id,public readonly string $name){}}
final class Course {
 private array $events=[];
 public function __construct(public readonly string $id,private string $name){}
 public static function create(string $id,string $name):self{if(trim($name)===''){throw new \InvalidArgumentException('Name required');}$course=new self($id,$name);$course->events[]=new CourseCreated($id,$name);return $course;}
 public function name():string{return $this->name;}
 public function pullEvents():array{$events=$this->events;$this->events=[];return $events;}
}
```
