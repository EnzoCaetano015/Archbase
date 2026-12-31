```typescript
import { useQuery } from "@tanstack/react-query"
import { useSessionClient } from "../session/client"
export const postKey = (scope: string, id: string) => ["post", scope, id] as const
export function usePost(id: string) {
  const client = useSessionClient()
  return useQuery({
    queryKey: postKey(client.scope, id),
    queryFn: ({ signal }) => client.getPost(id, signal),
    enabled: id.length > 0,
  })
}
```
