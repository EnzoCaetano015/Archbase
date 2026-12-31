```go
package v1
import("encoding/json";"net/http";"example.com/go-feature-clean/internal/app/items")
func Register(uc items.Registrar)http.HandlerFunc{return func(w http.ResponseWriter,r *http.Request){
 var input struct{Name string `json:"name"`};if json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&input)!=nil||input.Name==""{http.Error(w,"invalid input",400);return}
 if err:=uc.Register(r.Context(),input.Name);err!=nil{http.Error(w,"registration failed",500);return};w.WriteHeader(201)
}}
```
