```typescript
export type RemoteItem = { id: string; title: string }
export type ServerScope = {
  server: string
  generation(): number
  fetchItems(signal: AbortSignal): Promise<RemoteItem[]>
  commitItems(items: RemoteItem[], expectedGeneration: number): Promise<void>
}
export async function refreshItems(scope: ServerScope, signal: AbortSignal) {
  const generation = scope.generation()
  const items = await scope.fetchItems(signal)
  if (signal.aborted || scope.generation() !== generation) return
  // The operator must recheck generation inside its database write transaction.
  await scope.commitItems(items, generation)
}
```
