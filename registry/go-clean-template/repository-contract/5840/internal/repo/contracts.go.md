```go
package repo
import("context";"example.com/go-clean-template/internal/entity")
type TranslationRepo interface{Store(context.Context,entity.Translation)error}
type TranslationWebAPI interface{Translate(context.Context,entity.Translation)(entity.Translation,error)}
```
