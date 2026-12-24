import { palette } from '@area/ui-tokens';
import { Text, View } from 'react-native';

/** The number to act on, next to a destination or a tab. Not part of the public API. */
export function Count({ value }: { value: number }) {
  return (
    <View
      style={{
        minWidth: 24,
        paddingHorizontal: 8,
        paddingVertical: 2,
        borderRadius: 99,
        backgroundColor: palette.grenadine,
        alignItems: 'center',
      }}
    >
      <Text
        style={{
          color: palette.cassis,
          fontSize: 13,
          fontWeight: '600',
          fontVariant: ['tabular-nums'],
        }}
      >
        {value}
      </Text>
    </View>
  );
}
