import { space } from '@area/ui-tokens';
import type { ReactNode } from 'react';
import { Animated, Pressable, type ViewStyle } from 'react-native';
import { type Tone, tones, useTheme } from '../theme';
import { InkContext } from './ink';
import { usePress } from './press';

/** Props of {@link Card}. */
export type CardProps = {
  children: ReactNode;
  /** A surface of the theme, or a syrup. */
  variant?: 'surface' | 'soft' | Exclude<Tone, 'off'>;
  /** Inside another card: smaller corners and padding. */
  isNested?: boolean;
} & (
  | {
      /** Makes the whole card a control. It must then hold no other control. */
      onPress: () => void;
      /** Its name, such as the title written in it. */
      accessibilityLabel: string;
    }
  | { onPress?: never; accessibilityLabel?: never }
);

/** A surface that groups related content. The text inside a syrup takes its ink. */
export function Card(props: CardProps) {
  const { children, variant = 'surface', isNested = false, onPress, accessibilityLabel } = props;
  const { colors } = useTheme();
  const press = usePress();
  const syrup = variant === 'surface' || variant === 'soft' ? undefined : tones[variant];
  const style: ViewStyle = {
    borderRadius: isNested ? 20 : 34,
    paddingHorizontal: isNested ? 14 : space['5'] - 4,
    paddingVertical: isNested ? space['3'] : space['5'] - 4,
    gap: space['2'],
    backgroundColor: syrup?.tone ?? (variant === 'soft' ? colors.s2 : colors.s1),
  };
  const content = <InkContext.Provider value={syrup?.ink}>{children}</InkContext.Provider>;
  if (onPress === undefined) return <Animated.View style={style}>{content}</Animated.View>;
  return (
    <Animated.View style={press.style}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={accessibilityLabel}
        onPress={onPress}
        onPressIn={press.onPressIn}
        onPressOut={press.onPressOut}
        style={style}
      >
        {content}
      </Pressable>
    </Animated.View>
  );
}
