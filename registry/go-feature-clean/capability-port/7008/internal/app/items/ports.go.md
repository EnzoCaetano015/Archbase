```go
package items
import("context";"example.com/go-feature-clean/internal/app/items/entities")
type ItemCreator interface{Create(context.Context,entities.Item)error}
type Registrar interface{Register(context.Context,string)error}
```
