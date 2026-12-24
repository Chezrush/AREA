import type { LucideIcon } from 'lucide-react-native';
import { useContext } from 'react';
import { Animated, Pressable, Text } from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import { Icon } from './Icon';
import { InkContext } from './ink';
import { usePress } from './press';

/** Props of {@link ToolButton}: a visible label, or a name for the icon alone. */
export type ToolButtonProps = {
  icon: LucideIcon;
  onPress?: () => void;
  isDisabled?: boolean;
} & ({ label: string; 'aria-label'?: never } | { label?: never; 'aria-label': string });

/** A quiet control for toolbars and rows, often an icon alone. */
export function ToolButton({ icon, onPress, isDisabled = false, ...name }: ToolButtonProps) {
  const { colors } = useTheme();
  const ink = useContext(InkContext) ?? colors.ink;
  const press = usePress();
  const color = isDisabled ? colors.ink2 : ink;
  return (
    <Animated.View style={[press.style, { alignSelf: 'flex-start' }]}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={name.label ?? name['aria-label']}
        accessibilityState={{ disabled: isDisabled }}
        disabled={isDisabled}
        {...(onPress && { onPress })}
        onPressIn={press.onPressIn}
        onPressOut={press.onPressOut}
        style={({ pressed }) => ({
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: 'center',
          gap: 7,
          minWidth: touchTarget,
          minHeight: touchTarget,
          paddingHorizontal: name.label === undefined ? 0 : 12,
          borderRadius: 12,
          backgroundColor: pressed ? colors.s2 : 'transparent',
          opacity: isDisabled ? 0.55 : 1,
        })}
      >
        <Icon icon={icon} size={name.label === undefined ? 'md' : 'sm'} color={color} />
        {name.label !== undefined && <Text style={[text.label, { color }]}>{name.label}</Text>}
      </Pressable>
    </Animated.View>
  );
}
