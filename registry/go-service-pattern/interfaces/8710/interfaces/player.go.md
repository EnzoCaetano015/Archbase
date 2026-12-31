```go
package interfaces
import("context";"example.com/go-service-pattern/models")
type IPlayerRepository interface{GetPlayerByName(context.Context,string)(models.Player,error)}
type IPlayerService interface{GetScore(context.Context,string)(int,error)}
```
