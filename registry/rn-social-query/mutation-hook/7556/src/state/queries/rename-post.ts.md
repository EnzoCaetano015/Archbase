```typescript
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { useSessionClient } from "../session/client"
import { postKey } from "./post"
export function useRenamePost() {
  const client = useSessionClient()
  const cache = useQueryClient()
  return useMutation({
    mutationFn: ({ id, title }: { id: string; title: string }) => client.rename(id, title),
    onSuccess: (_, variables) => cache.invalidateQueries({
      queryKey: postKey(client.scope, variables.id),
    }),
  })
}
```
