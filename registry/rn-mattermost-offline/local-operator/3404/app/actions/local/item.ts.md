```typescript
import type { Database } from "@nozbe/watermelondb"
import { ItemModel } from "../../database/models/server/item"
export async function createLocalItem(database: Database, title: string) {
  if (!title.trim()) throw new Error("Title required")
  await database.write(async () => {
    await database.get<ItemModel>("items").create(model => { model.title = title })
  })
}
```
