```go
package main
import("net/http";"example.com/go-service-pattern/interfaces";"example.com/go-service-pattern/services";"example.com/go-service-pattern/controllers")
func BuildPlayerHandler(repository interfaces.IPlayerRepository)http.Handler{return controllers.Player(services.NewPlayerService(repository))}
```
