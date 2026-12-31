```tsx
import { ActivityIndicator, FlatList, Text } from "react-native"
import { useFeed } from "../state/queries/feed"
export function FeedScreen() {
  const feed = useFeed()
  if (feed.isPending) return <ActivityIndicator accessibilityLabel="Loading feed" />
  if (feed.isError) return <Text accessibilityRole="alert">Unable to load feed.</Text>
  const posts = feed.data.pages.flatMap(page => page.posts)
  return <FlatList data={posts} keyExtractor={post => post.id}
    renderItem={({ item }) => <Text>{item.title}</Text>}
    onEndReached={() => {
      if (feed.hasNextPage && !feed.isFetchingNextPage) void feed.fetchNextPage()
    }} />
}
```
