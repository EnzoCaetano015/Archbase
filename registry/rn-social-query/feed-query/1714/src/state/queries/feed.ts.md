```typescript
import { useInfiniteQuery } from "@tanstack/react-query"
import { useSessionClient } from "../session/client"
export function useFeed() {
  const client = useSessionClient()
  return useInfiniteQuery({
    queryKey: ["feed", client.scope],
    initialPageParam: null as string | null,
    queryFn: ({ pageParam, signal }) => client.page(pageParam, signal),
    getNextPageParam: (page) => page.cursor ?? undefined,
  })
}
```
