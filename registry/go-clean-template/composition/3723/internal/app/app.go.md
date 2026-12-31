```go
package app
import("net/http";"example.com/go-clean-template/internal/repo";"example.com/go-clean-template/internal/usecase/translation";"example.com/go-clean-template/internal/controller/restapi")
func NewHandler(store repo.TranslationRepo,api repo.TranslationWebAPI)http.Handler{return restapi.Translate(translation.New(store,api))}
```
