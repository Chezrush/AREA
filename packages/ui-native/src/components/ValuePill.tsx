import { radius } from '@area/ui-tokens';
import { CircleAlert } from 'lucide-react-native';
import type { ReactNode } from 'react';
import { Pressable, Text, View } from 'react-native';
import { touchTarget, useTheme } from '../theme';
import { Icon } from './Icon';

/** Props of {@link ValuePill}. */
export type ValuePillProps = {
  /** The name of the value for a person, such as "Subject". */
  label: string;
  /** A small ServiceDrop of the step that gives the value. The pill shrinks it. */
  mark?: ReactNode;
  /** "pick" is the large pill of a list of values to choose from. */
  size?: 'inline' | 'pick';
  onPress?: () => void;
} & (
  | { error?: false; errorLabel?: string }
  | {
      /** The reference no longer points to a value. */
      error: boolean;
      /** Read after the label, such as "missing value". */
      errorLabel: string;
    }
);

/** A value taken from an earlier step, such as `{{ trigger.subject }}`, shown by its name. */
export function ValuePill({
  label,
  mark,
  size = 'inline',
  onPress,
  error = false,
  errorLabel,
}: ValuePillProps) {
  const { colors } = useTheme();
  const isPick = size === 'pick';
  const ink = error ? colors.danger : colors.ink;
  const name = error && errorLabel !== undefined ? `${label}, ${errorLabel}` : label;
  const height = isPick ? touchTarget : 28;
  const pill = {
    flexDirection: 'row',
    alignItems: 'center',
    alignSelf: 'flex-start',
    maxWidth: '100%',
    gap: 6,
    minHeight: height,
    paddingVertical: isPick ? 6 : 2,
    paddingLeft: isPick ? 8 : 4,
    paddingRight: isPick ? 14 : 9,
    borderRadius: isPick ? radius.field : radius.chip,
    backgroundColor: error ? colors.dangerSoft : colors.s2,
  } as const;
  const content = (
    <>
      {error && <Icon icon={CircleAlert} size="sm" color={ink} />}
      {mark !== undefined && (
        <View style={{ margin: -6, transform: [{ scale: 0.6 }] }}>{mark}</View>
      )}
      <Text
        numberOfLines={1}
        style={{ flexShrink: 1, color: ink, fontSize: isPick ? 15 : 14, fontWeight: '500' }}
      >
        {label}
      </Text>
    </>
  );
  return onPress ? (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={name}
      onPress={onPress}
      // The pill stays small in a sentence; its target is taller than it looks.
      hitSlop={Math.max(0, (touchTarget - height) / 2)}
      style={({ pressed }) => [pill, { opacity: pressed ? 0.7 : 1 }]}
    >
      {content}
    </Pressable>
  ) : (
    <View accessible accessibilityLabel={name} style={pill}>
      {content}
    </View>
  );
}
