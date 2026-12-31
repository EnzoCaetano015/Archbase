```typescript
import { createQuery } from "react-query-kit"
export type Post = { id: string; title: string }
export type PostsClient = { list(): Promise<Post[]> }
export function createPostsQuery(client: PostsClient) {
  return createQuery<Post[], void, Error>({
    queryKey: ["posts"],
    fetcher: () => client.list(),
  })
}
```
