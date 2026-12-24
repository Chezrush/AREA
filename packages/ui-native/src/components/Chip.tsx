import { palette, radius, space } from '@area/ui-tokens';
import { type LucideIcon, X } from 'lucide-react-native';
import { useContext } from 'react';
import { Pressable, Text, View } from 'react-native';
import { type Tone, useTheme, useTone } from '../theme';
import { Icon } from './Icon';
import { InkContext } from './ink';

/** Props of {@link Chip}. */
export type ChipProps = {
  label: string;
  variant?: 'solid' | 'soft' | 'bare';
  /** Makes the chip a tag in the colour of a syrup. It replaces the colours of the variant. */
  tone?: Tone;
  icon?: LucideIcon;
} & (
  | { onRemove?: never; removeLabel?: never }
  | {
      /** Adds a button that removes the chip. */
      onRemove: () => void;
      /** Name of that button, such as "Remove {label}". */
      removeLabel: string;
    }
);

/** A short tag: a category, a value, an address already typed. */
export function Chip({ label, icon, tone, variant = 'solid', onRemove, removeLabel }: ChipProps) {
  const { colors } = useTheme();
  const toned = useTone(tone ?? 'off');
  const surfaceInk = useContext(InkContext);
  const isToned = tone !== undefined;
  const looks = {
    solid: { ground: palette.cassis, ink: palette.orgeat },
    soft: { ground: colors.s2, ink: colors.ink },
    bare: { ground: 'transparent', ink: surfaceInk ?? colors.ink },
  };
  const { ground, ink } = isToned ? { ground: toned.tone, ink: toned.ink } : looks[variant];
  const isBare = !isToned && variant === 'bare';
  const fontSize = isToned ? 13 : 14;
  return (
    <View
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        alignSelf: 'flex-start',
        maxWidth: '100%',
        gap: 6,
        minHeight: isToned ? space['6'] : 30,
        paddingVertical: isToned ? 0 : space['1'],
        paddingLeft: isBare ? 0 : icon && !isToned ? 9 : space['3'],
        paddingRight: isBare ? 0 : space['3'],
        borderRadius: radius.full,
        backgroundColor: ground,
      }}
    >
      {icon && <Icon icon={icon} size="sm" color={ink} />}
      <Text
        numberOfLines={1}
        style={{
          flexShrink: 1,
          color: ink,
          fontSize,
          lineHeight: Math.round(fontSize * 1.2),
          fontWeight: isToned ? '700' : '600',
          letterSpacing: fontSize * -0.01,
        }}
      >
        {label}
      </Text>
      {onRemove && (
        // The hit slop widens the 26 px button to a 48 dp target.
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={removeLabel}
          onPress={onRemove}
          hitSlop={11}
          style={({ pressed }) => ({
            width: 26,
            height: 26,
            marginRight: -6,
            alignItems: 'center',
            justifyContent: 'center',
            opacity: pressed ? 0.7 : 1,
          })}
        >
          <Icon icon={X} size="sm" color={ink} />
        </Pressable>
      )}
    </View>
  );
}
