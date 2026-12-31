```tsx
import { Button, Text, View } from "react-native"
import { usePreference } from "../context/PreferenceContext"
export function WelcomeScreen() {
  const { name, setName } = usePreference()
  return <View>
    <Text accessibilityRole="header">Welcome {name}</Text>
    <Button title="Reset display name" onPress={() => setName("")} />
  </View>
}
```
