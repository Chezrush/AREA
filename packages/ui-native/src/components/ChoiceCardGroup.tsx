import { space } from '@area/ui-tokens';
import { Lock, type LucideIcon } from 'lucide-react-native';
import { Animated, Pressable, Text, useWindowDimensions, View } from 'react-native';
import { text, useTheme } from '../theme';
import { useControllable } from './controllable';
import { FieldLabel, FieldNotes, type FieldTextProps, fieldRoot } from './field';
import { Icon } from './Icon';
import { usePress } from './press';

/** One card of a {@link ChoiceCardGroup}. */
export interface Choice {
  id: string;
  title: string;
  description: string;
  icon: LucideIcon;
  /** Why it cannot be chosen. The card is disabled while it is set. */
  disabledReason?: string;
}

/** From this width the cards stand side by side. */
const wide = 640;

/** Props of {@link ChoiceCardGroup}. */
export type ChoiceCardGroupProps = FieldTextProps & {
  choices: readonly Choice[];
  /** Cards side by side on a wide screen. */
  columns?: 2 | 3;
  value?: string | null;
  defaultValue?: string;
  onChange?: (value: string) => void;
  isDisabled?: boolean;
};

/** One choice among a few that each need an explanation. */
export function ChoiceCardGroup({
  label,
  hint,
  error,
  choices,
  columns = 2,
  value,
  defaultValue,
  onChange,
  isDisabled = false,
}: ChoiceCardGroupProps) {
  const { width } = useWindowDimensions();
  const [chosen, choose] = useControllable<string | null>(value, defaultValue ?? null, (next) => {
    if (next !== null) onChange?.(next);
  });
  const isWide = width >= wide;
  return (
    <View accessibilityRole="radiogroup" accessibilityLabel={label} style={fieldRoot}>
      <FieldLabel label={label} />
      <View
        style={{
          flexDirection: isWide ? 'row' : 'column',
          flexWrap: isWide ? 'wrap' : 'nowrap',
          gap: space['2'],
        }}
      >
        {choices.map((choice) => (
          <View
            key={choice.id}
            style={isWide && { flexGrow: 1, flexBasis: columns === 3 ? '30%' : '45%' }}
          >
            <ChoiceCard
              choice={choice}
              isSelected={chosen === choice.id}
              isDisabled={isDisabled || choice.disabledReason !== undefined}
              onPress={() => chosen !== choice.id && choose(choice.id)}
            />
          </View>
        ))}
      </View>
      <FieldNotes hint={hint} error={error} />
    </View>
  );
}

function ChoiceCard({
  choice,
  isSelected,
  isDisabled,
  onPress,
}: {
  choice: Choice;
  isSelected: boolean;
  isDisabled: boolean;
  onPress: () => void;
}) {
  const { colors } = useTheme();
  const press = usePress();
  const ink = isDisabled ? colors.ink2 : isSelected ? colors.ground : colors.ink;
  const detail = choice.disabledReason ?? choice.description;
  return (
    <Animated.View style={press.style}>
      <Pressable
        accessibilityRole="radio"
        accessibilityLabel={choice.title}
        accessibilityHint={detail}
        accessibilityState={{ checked: isSelected, disabled: isDisabled }}
        disabled={isDisabled}
        onPress={onPress}
        onPressIn={press.onPressIn}
        onPressOut={press.onPressOut}
        style={{
          minHeight: 84,
          gap: space['1'],
          padding: 12,
          borderRadius: 20,
          borderWidth: 2,
          borderStyle: isDisabled ? 'dashed' : 'solid',
          borderColor: isDisabled ? colors.line : isSelected ? colors.ink : colors.s2,
          backgroundColor: isDisabled ? 'transparent' : isSelected ? colors.ink : colors.s2,
        }}
      >
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: space['2'] }}>
          <Icon icon={choice.icon} size="sm" color={ink} />
          <Text style={[text.bodyStrong, { flex: 1, color: ink }]}>{choice.title}</Text>
        </View>
        <View style={{ flexDirection: 'row', alignItems: 'flex-start', gap: space['1'] }}>
          {choice.disabledReason !== undefined && <Icon icon={Lock} size="sm" color={ink} />}
          <Text
            style={[
              text.caption,
              {
                flex: 1,
                color: isSelected && !isDisabled ? colors.ground : colors.ink2,
                opacity: isSelected && !isDisabled ? 0.75 : 1,
              },
            ]}
          >
            {detail}
          </Text>
        </View>
      </Pressable>
    </Animated.View>
  );
}
