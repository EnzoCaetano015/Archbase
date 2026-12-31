```go
package handler
import("encoding/json";"errors";"net/http";"strconv";"example.com/go-book-clean/app/repository";"example.com/go-book-clean/app/usecase/book_page")
func Book(uc book_page.UseCase) http.HandlerFunc {return func(w http.ResponseWriter,r *http.Request){
 id,err:=strconv.Atoi(r.URL.Query().Get("id"));if err!=nil||id<=0{http.Error(w,"invalid id",400);return}
 book,err:=uc.Get(r.Context(),id);if errors.Is(err,repository.ErrNotFound){http.Error(w,"not found",404);return};if err!=nil{http.Error(w,"request failed",500);return}
 w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(book)
}}
```
