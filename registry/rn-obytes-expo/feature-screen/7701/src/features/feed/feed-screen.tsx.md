```tsx
import { FlatList, Text, type ListRenderItem } from "react-native"
import type { Post } from "./api"
import { PostCard } from "./components/post-card"
type Props = { posts: Post[]; onOpen: (id: string) => void }
export function FeedScreen({ posts, onOpen }: Props) {
  const renderItem: ListRenderItem<Post> = ({ item }) =>
    <PostCard post={item} onPress={() => onOpen(item.id)} />
  return <FlatList data={posts} renderItem={renderItem} keyExtractor={post => post.id}
    ListEmptyComponent={<Text>No posts.</Text>} />
}
```
