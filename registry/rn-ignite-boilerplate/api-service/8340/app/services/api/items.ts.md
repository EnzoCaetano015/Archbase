```typescript
import { create, type ApisauceInstance } from "apisauce"
export type Item = { id: string; title: string }
type Result = { kind: "ok"; items: Item[] } | { kind: "unavailable" | "invalid-data" }
function isItem(value: unknown): value is Item {
  return typeof value === "object" && value !== null &&
    "id" in value && typeof value.id === "string" &&
    "title" in value && typeof value.title === "string"
}
export class ItemsApi {
  private readonly client: ApisauceInstance
  constructor(baseURL: string) { this.client = create({ baseURL, timeout: 10000 }) }
  async list(): Promise<Result> {
    const response = await this.client.get<unknown>("/items")
    if (!response.ok) return { kind: "unavailable" }
    if (!Array.isArray(response.data) || !response.data.every(isItem)) return { kind: "invalid-data" }
    return { kind: "ok", items: response.data }
  }
}
```
