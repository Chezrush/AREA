import { Platform, View } from 'react-native';
import { useTheme } from '../theme';

/** The circle of a radio choice. It is decorative: the row carries the state. */
export function RadioMark({ isSelected }: { isSelected: boolean }) {
  const { colors } = useTheme();
  return (
    <View
      style={{
        width: 22,
        height: 22,
        borderRadius: 11,
        borderWidth: 2,
        borderColor: isSelected ? colors.ink : colors.edge,
        backgroundColor: colors.s1,
        alignItems: 'center',
        justifyContent: 'center',
      }}
    >
      {isSelected && (
        <View
          style={{
            width: 12,
            height: 12,
            borderRadius: 6,
            // Android writes its own radio dot in the ink.
            backgroundColor: Platform.OS === 'android' ? colors.ink : colors.accent,
          }}
        />
      )}
    </View>
  );
}
