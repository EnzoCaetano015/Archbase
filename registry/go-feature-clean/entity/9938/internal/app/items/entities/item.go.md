```go
package entities
import("errors";"strings")
type Item struct { Name string }
func NewItem(name string)(Item,error){name=strings.TrimSpace(name);if name==""{return Item{},errors.New("name is required")};return Item{Name:name},nil}
```
