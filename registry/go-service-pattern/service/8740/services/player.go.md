```go
package services
import("context";"fmt";"example.com/go-service-pattern/interfaces")
type PlayerService struct{repository interfaces.IPlayerRepository}
func NewPlayerService(r interfaces.IPlayerRepository)*PlayerService{return &PlayerService{repository:r}}
func(s *PlayerService)GetScore(ctx context.Context,name string)(int,error){p,err:=s.repository.GetPlayerByName(ctx,name);if err!=nil{return 0,fmt.Errorf("get player: %w",err)};return p.Score,nil}
```
