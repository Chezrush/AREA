import { Stack } from 'expo-router';
import { StyleSheet, Text, View } from 'react-native';

/** Home screen, a placeholder until the server address and login screens exist. */
export default function HomeScreen() {
  return (
    <View style={styles.container}>
      <Stack.Screen options={{ title: 'AREA' }} />
      <Text>AREA</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#fff',
    alignItems: 'center',
    justifyContent: 'center',
  },
});
