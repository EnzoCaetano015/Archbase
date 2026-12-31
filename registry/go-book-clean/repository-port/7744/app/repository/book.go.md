```go
package repository
import("context";"errors";"example.com/go-book-clean/entity")
var ErrNotFound = errors.New("book not found")
type BookRepository interface { Get(context.Context, int) (*entity.Book, error) }
```
