```go
package restapi
import("context";"encoding/json";"net/http";"example.com/go-clean-template/internal/entity")
type Translator interface{Translate(context.Context,string)(entity.Translation,error)}
func Translate(uc Translator)http.HandlerFunc{return func(w http.ResponseWriter,r *http.Request){text:=r.URL.Query().Get("text");if text==""{http.Error(w,"text required",400);return};result,err:=uc.Translate(r.Context(),text);if err!=nil{http.Error(w,"translation failed",500);return};w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(result)}}
```
