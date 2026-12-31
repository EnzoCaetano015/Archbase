```typescript
import { Model } from "@nozbe/watermelondb"
import { field } from "@nozbe/watermelondb/decorators"
export class ItemModel extends Model {
  static table = "items"
  @field("title") title!: string
}
```
