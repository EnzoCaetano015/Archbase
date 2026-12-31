```tsx
import { createContext, useContext, useMemo, type PropsWithChildren } from "react"
import { useMMKVString } from "react-native-mmkv"
type Preference = { name: string; setName: (name: string) => void }
const Context = createContext<Preference | null>(null)
export function PreferenceProvider({ children }: PropsWithChildren) {
  const [name, persistName] = useMMKVString("example.display-name")
  const value = useMemo(() => ({
    name: name ?? "",
    setName: (next: string) => persistName(next.trim()),
  }), [name, persistName])
  return <Context.Provider value={value}>{children}</Context.Provider>
}
export function usePreference() {
  const value = useContext(Context)
  if (!value) throw new Error("PreferenceProvider is required")
  return value
}
```
