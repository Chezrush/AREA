import { Text, View } from 'react-native';
import { text, useTheme } from '../theme';

/** Props of {@link Divider}. */
export interface DividerProps {
  orientation?: 'horizontal' | 'vertical';
  /** Words written in the middle of a horizontal line, such as "or with your e-mail". */
  label?: string;
}

/** A line between two groups. */
export function Divider({ orientation = 'horizontal', label }: DividerProps) {
  const { colors } = useTheme();
  if (label !== undefined) {
    const line = <View style={{ flex: 1, height: 1, backgroundColor: colors.line }} />;
    return (
      <View style={{ alignSelf: 'stretch', flexDirection: 'row', alignItems: 'center', gap: 12 }}>
        {line}
        <Text style={[text.label, { flexShrink: 1, color: colors.ink2 }]}>{label}</Text>
        {line}
      </View>
    );
  }
  return (
    <View
      role="separator"
      style={[
        { alignSelf: 'stretch', backgroundColor: colors.line },
        orientation === 'horizontal' ? { height: 1 } : { width: 1 },
      ]}
    />
  );
}
