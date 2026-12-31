```go
package usecase
import("context";"example.com/go-feature-clean/internal/app/items";"example.com/go-feature-clean/internal/app/items/entities")
type Register struct{creator items.ItemCreator}
func New(creator items.ItemCreator)*Register{return &Register{creator:creator}}
func(u *Register)Register(ctx context.Context,name string)error{item,err:=entities.NewItem(name);if err!=nil{return err};return u.creator.Create(ctx,item)}
```
