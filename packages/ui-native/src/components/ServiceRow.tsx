import { ChevronRight } from 'lucide-react-native';
import type { ReactNode } from 'react';
import { Platform, Pressable, Text, View } from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import { Icon } from './Icon';

/** Props of {@link ServiceRow}. */
export interface ServiceRowProps {
  /** A ServiceDrop. */
  mark: ReactNode;
  name: string;
  detail?: string;
  /** A StatusBadge or a Button, after the name. */
  trailing?: ReactNode;
  /** Makes the row a choice. A control in `trailing` keeps its own press. */
  onPress?: () => void;
  isDisabled?: boolean;
}

/** One service, to choose or to manage. */
export function ServiceRow({
  mark,
  name,
  detail,
  trailing,
  onPress,
  isDisabled = false,
}: ServiceRowProps) {
  const { colors } = useTheme();
  const isAndroid = Platform.OS === 'android';
  const main = { flex: 1, flexDirection: 'row', alignItems: 'center', gap: 14 } as const;
  const content = (
    <>
      {mark}
      <View style={{ flex: 1 }}>
        <Text
          style={[
            text.bodyStrong,
            { fontSize: isAndroid ? 16 : 17, fontWeight: isAndroid ? '500' : '600' },
            { color: colors.ink },
          ]}
        >
          {name}
        </Text>
        {detail !== undefined && (
          <Text style={[text.label, { fontSize: 14, color: colors.ink2 }]}>{detail}</Text>
        )}
      </View>
    </>
  );
  return (
    <View
      style={{
        flexDirection: 'row',
        flexWrap: 'wrap',
        alignItems: 'center',
        gap: 14,
        minHeight: isAndroid ? 64 : 60,
        paddingVertical: 10,
        paddingLeft: isAndroid ? 20 : 16,
        paddingRight: 16,
        opacity: isDisabled ? 0.55 : 1,
      }}
    >
      {onPress ? (
        <Pressable
          accessibilityRole="button"
          accessibilityState={{ disabled: isDisabled }}
          disabled={isDisabled}
          onPress={onPress}
          style={({ pressed }) => [main, { minHeight: touchTarget, opacity: pressed ? 0.7 : 1 }]}
        >
          {content}
          {trailing === undefined && <Icon icon={ChevronRight} color={colors.ink2} />}
        </Pressable>
      ) : (
        <View accessible style={main}>
          {content}
        </View>
      )}
      {trailing}
      {onPress && trailing !== undefined && <Icon icon={ChevronRight} color={colors.ink2} />}
    </View>
  );
}
