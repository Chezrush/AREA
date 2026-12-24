import type { ReactNode } from 'react';
import { Text, View } from 'react-native';
import { text, useTheme } from '../theme';

/** Props of {@link KeyValue}. */
export interface KeyValueProps {
  rows: readonly { label: string; value: ReactNode }[];
  /** Names beside their values, or above them on a narrow screen. */
  layout?: 'columns' | 'stacked';
}

/** Facts about one thing, each with its name. */
export function KeyValue({ rows, layout = 'columns' }: KeyValueProps) {
  const { colors } = useTheme();
  const isColumns = layout === 'columns';
  return (
    <View style={{ gap: 10 }}>
      {rows.map((row) => (
        <View
          key={row.label}
          accessible
          style={{ flexDirection: isColumns ? 'row' : 'column', gap: isColumns ? 18 : 2 }}
        >
          <Text style={[text.caption, { color: colors.ink2 }, isColumns && { width: 104 }]}>
            {row.label}
          </Text>
          <View style={isColumns && { flex: 1, minWidth: 0 }}>
            {typeof row.value === 'string' || typeof row.value === 'number' ? (
              <Text style={[text.bodyStrong, { color: colors.ink }]}>{row.value}</Text>
            ) : (
              row.value
            )}
          </View>
        </View>
      ))}
    </View>
  );
}
