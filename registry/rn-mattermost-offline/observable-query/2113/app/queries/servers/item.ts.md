```typescript
import { Q, type Database } from "@nozbe/watermelondb"
import { ItemModel } from "../../database/models/server/item"
export function observeItems(database: Database) {
  return database.get<ItemModel>("items").query(Q.sortBy("title", Q.asc)).observe()
}
```
