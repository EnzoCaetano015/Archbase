```go
package translation
import("context";"example.com/go-clean-template/internal/entity";"example.com/go-clean-template/internal/repo")
type UseCase struct{storage repo.TranslationRepo; api repo.TranslationWebAPI}
func New(storage repo.TranslationRepo,api repo.TranslationWebAPI)*UseCase{return &UseCase{storage:storage,api:api}}
func(u *UseCase)Translate(ctx context.Context,text string)(entity.Translation,error){result,err:=u.api.Translate(ctx,entity.Translation{Text:text});if err!=nil{return entity.Translation{},err};if err=u.storage.Store(ctx,result);err!=nil{return entity.Translation{},err};return result,nil}
```
