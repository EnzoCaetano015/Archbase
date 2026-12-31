```tsx
import { Pressable, Text } from "react-native"
type Props = { title: string; onPress: () => void }
export function Button({ title, onPress }: Props) {
  return <Pressable accessibilityRole="button" onPress={onPress} hitSlop={8}>
    <Text>{title}</Text>
  </Pressable>
}
```
