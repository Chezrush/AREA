import { radius, space } from '@area/ui-tokens';
import type { LucideIcon } from 'lucide-react-native';
import { Animated, Pressable, Text, View } from 'react-native';
import { text, useTheme } from '../theme';
import { FieldLabel, fieldRoot } from './field';
import { Icon } from './Icon';
import { usePress } from './press';

/** One segment of a {@link SegmentedControl}. */
export interface Segment {
  id: string;
  label: string;
  icon?: LucideIcon;
  count?: number;
}

/** Props of {@link SegmentedControl}. */
export interface SegmentedControlProps {
  /** Names the group. It is shown only with `isLabelVisible`. */
  label: string;
  /** Writes the label above the segments, as next to a search field. */
  isLabelVisible?: boolean;
  options: readonly Segment[];
  selected: readonly string[];
  onChange: (selected: string[]) => void;
  /** Several filters at once. Without it exactly one segment is chosen. */
  isMultiple?: boolean;
}

/** A short row of filters or of exclusive choices. */
export function SegmentedControl({
  label,
  isLabelVisible = false,
  options,
  selected,
  onChange,
  isMultiple = false,
}: SegmentedControlProps) {
  const toggle = (id: string) => {
    if (isMultiple) {
      onChange(
        selected.includes(id) ? selected.filter((other) => other !== id) : [...selected, id],
      );
    } else if (!selected.includes(id)) {
      onChange([id]);
    }
  };
  return (
    <View style={fieldRoot}>
      {isLabelVisible && <FieldLabel label={label} />}
      <View
        {...(!isMultiple && { accessibilityRole: 'radiogroup' as const })}
        accessibilityLabel={label}
        style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 6 }}
      >
        {options.map((option) => (
          <SegmentButton
            key={option.id}
            segment={option}
            isSelected={selected.includes(option.id)}
            role={isMultiple ? 'togglebutton' : 'radio'}
            onPress={() => toggle(option.id)}
          />
        ))}
      </View>
    </View>
  );
}

function SegmentButton({
  segment,
  isSelected,
  role,
  onPress,
}: {
  segment: Segment;
  isSelected: boolean;
  role: 'radio' | 'togglebutton';
  onPress: () => void;
}) {
  const { colors } = useTheme();
  const press = usePress();
  const ink = isSelected ? colors.ground : colors.ink2;
  const look = [text.label, { color: ink, fontWeight: isSelected ? '600' : '500' } as const];
  return (
    <Animated.View style={press.style}>
      <Pressable
        accessibilityRole={role}
        accessibilityLabel={
          segment.count === undefined ? segment.label : `${segment.label} ${segment.count}`
        }
        accessibilityState={{ checked: isSelected }}
        onPress={onPress}
        onPressIn={press.onPressIn}
        onPressOut={press.onPressOut}
        style={{
          flexDirection: 'row',
          alignItems: 'center',
          gap: 7,
          minHeight: 52,
          paddingHorizontal: space['4'],
          borderRadius: radius.full,
          backgroundColor: isSelected ? colors.ink : 'transparent',
        }}
      >
        {segment.icon && <Icon icon={segment.icon} size="sm" color={ink} />}
        <Text style={look}>{segment.label}</Text>
        {segment.count !== undefined && (
          <Text style={[look, { fontVariant: ['tabular-nums'] }]}>{segment.count}</Text>
        )}
      </Pressable>
    </Animated.View>
  );
}
