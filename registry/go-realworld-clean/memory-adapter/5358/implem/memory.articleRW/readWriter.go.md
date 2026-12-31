```go
package memory
import("context";"sync";"example.com/go-realworld-clean/domain";"example.com/go-realworld-clean/uc")
type Store struct{mu sync.RWMutex; articles map[string]domain.Article}
func New(articles []domain.Article)*Store{s:=&Store{articles:map[string]domain.Article{}};for _,a:=range articles{s.articles[a.Slug]=a};return s}
func(s *Store)GetBySlug(ctx context.Context,slug string)(domain.Article,error){if err:=ctx.Err();err!=nil{return domain.Article{},err};s.mu.RLock();defer s.mu.RUnlock();a,ok:=s.articles[slug];if !ok{return domain.Article{},uc.ErrNotFound};return a,nil}
```
