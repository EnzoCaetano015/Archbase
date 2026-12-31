```go
package book_page
import("context";"fmt";"example.com/go-book-clean/app/repository";"example.com/go-book-clean/entity")
type usecase struct { books repository.BookRepository }
func New(books repository.BookRepository) UseCase { return &usecase{books: books} }
func(u *usecase)Get(ctx context.Context,id int)(*entity.Book,error){
 if id<=0{return nil,fmt.Errorf("invalid book id")}; return u.books.Get(ctx,id)
}
```
