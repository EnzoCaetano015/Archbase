```tsx
import { Pressable, Text } from "react-native"
import type { Post } from "../api"
export function PostCard({ post, onPress }: { post: Post; onPress: () => void }) {
  return <Pressable accessibilityRole="button" accessibilityLabel={"Open " + post.title} onPress={onPress}>
    <Text>{post.title}</Text>
  </Pressable>
}
```
