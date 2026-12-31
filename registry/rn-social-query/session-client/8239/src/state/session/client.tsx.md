```tsx
import { createContext, useContext, type PropsWithChildren } from "react"
export type Post = { id: string; title: string }
export type Page = { posts: Post[]; cursor?: string }
export type SessionClient = {
  scope: string
  getPost(id: string, signal: AbortSignal): Promise<Post>
  page(cursor: string | null, signal: AbortSignal): Promise<Page>
  rename(id: string, title: string): Promise<void>
}
const Context = createContext<SessionClient | null>(null)
export function SessionClientProvider({ client, children }: PropsWithChildren<{ client: SessionClient }>) {
  return <Context.Provider value={client}>{children}</Context.Provider>
}
export function useSessionClient() {
  const client = useContext(Context)
  if (!client) throw new Error("Session client is required")
  return client
}
```
