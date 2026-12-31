```go
package uc
import("context";"errors";"example.com/go-realworld-clean/domain")
var ErrNotFound=errors.New("article not found")
type ArticleRW interface{GetBySlug(context.Context,string)(domain.Article,error)}
type Handler interface{ArticleGet(context.Context,string)(domain.Article,error)}
```
