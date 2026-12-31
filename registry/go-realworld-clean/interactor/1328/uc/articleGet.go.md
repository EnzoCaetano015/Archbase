```go
package uc
import("context";"example.com/go-realworld-clean/domain")
type interactor struct{articles ArticleRW}
func New(articles ArticleRW)Handler{return &interactor{articles:articles}}
func(i *interactor)ArticleGet(ctx context.Context,slug string)(domain.Article,error){return i.articles.GetBySlug(ctx,slug)}
```
