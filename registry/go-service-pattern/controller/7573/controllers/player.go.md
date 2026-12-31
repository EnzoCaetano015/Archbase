```go
package controllers
import("encoding/json";"net/http";"example.com/go-service-pattern/interfaces")
func Player(service interfaces.IPlayerService)http.HandlerFunc{return func(w http.ResponseWriter,r *http.Request){
 name:=r.URL.Query().Get("name");if name==""{http.Error(w,"name required",400);return};score,err:=service.GetScore(r.Context(),name);if err!=nil{http.Error(w,"score unavailable",500);return};w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(struct{Score int `json:"score"`}{score})
}}
```
