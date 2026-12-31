```tsx
import { NavigationContainer } from "@react-navigation/native"
import { createNativeStackNavigator } from "@react-navigation/native-stack"
import { Text } from "react-native"
type Routes = { Home: undefined }
const Stack = createNativeStackNavigator<Routes>()
function Home() { return <Text accessibilityRole="header">Home</Text> }
export function Navigation() {
  return <NavigationContainer><Stack.Navigator>
    <Stack.Screen name="Home" component={Home} />
  </Stack.Navigator></NavigationContainer>
}
```
