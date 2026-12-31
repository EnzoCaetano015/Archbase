```tsx
import { Pressable, Text } from "react-native"
type Props = { title: string; onPress: () => void }
export function Button({ title, onPress }: Props) {
  return <Pressable accessibilityRole="button" onPress={onPress} android_ripple={{ color: "#dddddd" }}>
    <Text>{title}</Text>
  </Pressable>
}
```
