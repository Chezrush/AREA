import { useState } from 'react';
import {
  ActivityIndicator,
  FlatList,
  Pressable,
  SafeAreaView,
  StyleSheet,
  Switch,
  Text,
  TextInput,
  View,
} from 'react-native';
import { StatusBar } from 'expo-status-bar';
import { getLocales } from 'expo-localization';

// PoC AREA mobile : spécification commune aux trois stacks, voir doc/mobile/benchmark/README.md.

type Workflow = { id: string; name: string; enabled: boolean; lastRun: string | null };

const strings = {
  fr: {
    title: 'Mes workflows',
    serverLabel: 'Adresse du serveur',
    load: 'Charger',
    empty: 'Aucun workflow',
    error: 'Serveur injoignable',
    lastRun: 'Dernière exécution',
    never: 'jamais',
    toggle: (name: string) => `Activer ${name}`,
  },
  en: {
    title: 'My workflows',
    serverLabel: 'Server address',
    load: 'Load',
    empty: 'No workflow',
    error: 'Server unreachable',
    lastRun: 'Last run',
    never: 'never',
    toggle: (name: string) => `Enable ${name}`,
  },
};

const lang = getLocales()[0]?.languageCode === 'fr' ? 'fr' : 'en';
const t = strings[lang];

export default function App() {
  const [serverUrl, setServerUrl] = useState('http://10.0.2.2:8080');
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(false);

  async function load() {
    setLoading(true);
    setError(false);
    try {
      const res = await fetch(`${serverUrl}/workflows`);
      if (!res.ok) throw new Error(String(res.status));
      setWorkflows(await res.json());
    } catch {
      setError(true);
    } finally {
      setLoading(false);
    }
  }

  async function toggle(wf: Workflow, enabled: boolean) {
    setWorkflows((list) => list.map((w) => (w.id === wf.id ? { ...w, enabled } : w)));
    try {
      const res = await fetch(`${serverUrl}/workflows/${wf.id}/enabled`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ enabled }),
      });
      if (!res.ok) throw new Error(String(res.status));
    } catch {
      setWorkflows((list) => list.map((w) => (w.id === wf.id ? { ...w, enabled: !enabled } : w)));
      setError(true);
    }
  }

  return (
    <SafeAreaView style={styles.container}>
      <Text style={styles.title} accessibilityRole="header">
        {t.title}
      </Text>
      <Text nativeID="serverLabel" style={styles.label}>
        {t.serverLabel}
      </Text>
      <View style={styles.row}>
        <TextInput
          style={styles.input}
          value={serverUrl}
          onChangeText={setServerUrl}
          autoCapitalize="none"
          autoCorrect={false}
          keyboardType="url"
          accessibilityLabelledBy="serverLabel"
        />
        <Pressable style={styles.button} onPress={load} accessibilityRole="button">
          <Text style={styles.buttonText}>{t.load}</Text>
        </Pressable>
      </View>
      {loading && <ActivityIndicator />}
      {error && (
        <Text style={styles.error} accessibilityLiveRegion="polite">
          {t.error}
        </Text>
      )}
      <FlatList
        data={workflows}
        keyExtractor={(w) => w.id}
        ListEmptyComponent={<Text>{t.empty}</Text>}
        renderItem={({ item }) => (
          <View style={styles.item}>
            <View style={styles.itemText}>
              <Text style={styles.itemName}>{item.name}</Text>
              <Text>
                {t.lastRun} : {item.lastRun ?? t.never}
              </Text>
            </View>
            <Switch
              value={item.enabled}
              onValueChange={(v) => toggle(item, v)}
              accessibilityLabel={t.toggle(item.name)}
            />
          </View>
        )}
      />
      <StatusBar style="auto" />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, padding: 16, backgroundColor: '#fff' },
  title: { fontSize: 24, fontWeight: '700', marginVertical: 16, color: '#111' },
  label: { fontSize: 16, color: '#111' },
  row: { flexDirection: 'row', gap: 8, marginVertical: 8 },
  input: { flex: 1, minHeight: 48, borderWidth: 1, borderColor: '#555', paddingHorizontal: 8, color: '#111' },
  button: { minHeight: 48, minWidth: 48, paddingHorizontal: 16, justifyContent: 'center', backgroundColor: '#1a4fd6' },
  buttonText: { color: '#fff', fontWeight: '600' },
  error: { color: '#b00020', marginVertical: 8 },
  item: { flexDirection: 'row', alignItems: 'center', minHeight: 64, borderBottomWidth: 1, borderColor: '#ddd' },
  itemText: { flex: 1 },
  itemName: { fontSize: 16, fontWeight: '600', color: '#111' },
});
