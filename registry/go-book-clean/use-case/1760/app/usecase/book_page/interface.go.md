```go
package book_page
import("context";"example.com/go-book-clean/entity")
type UseCase interface { Get(context.Context, int) (*entity.Book, error) }
```
