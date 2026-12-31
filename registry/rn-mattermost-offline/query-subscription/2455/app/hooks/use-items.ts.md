```typescript
import { useEffect, useState } from "react"
import type { Database } from "@nozbe/watermelondb"
import type { ItemModel } from "../database/models/server/item"
import { observeItems } from "../queries/servers/item"
export function useItems(database: Database) {
  const [snapshot, setSnapshot] = useState<{
    database: Database; items: readonly ItemModel[]; failed: boolean
  }>({ database, items: [], failed: false })
  useEffect(() => {
    setSnapshot({ database, items: [], failed: false })
    const subscription = observeItems(database).subscribe({
      next: items => setSnapshot({ database, items, failed: false }),
      error: () => setSnapshot({ database, items: [], failed: true }),
    })
    return () => subscription.unsubscribe()
  }, [database])
  // Do not expose the old server snapshot before the new effect subscribes.
  return snapshot.database === database
    ? { items: snapshot.items, failed: snapshot.failed }
    : { items: [], failed: false }
}
```
