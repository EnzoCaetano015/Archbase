```tsx
import { NavigationContainer } from "@react-navigation/native"
import { createNativeStackNavigator } from "@react-navigation/native-stack"
import { WelcomeScreen } from "../screens/WelcomeScreen"
type Routes = { Welcome: undefined }
const Stack = createNativeStackNavigator<Routes>()
export function AppNavigator() {
  return <NavigationContainer><Stack.Navigator>
    <Stack.Screen name="Welcome" component={WelcomeScreen} />
  </Stack.Navigator></NavigationContainer>
}
```
