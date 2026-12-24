import { Search, X } from 'lucide-react-native';
import { useState } from 'react';
import { Platform, Pressable, TextInput, View } from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import { useControllable } from './controllable';
import { FieldLabel, fieldRoot, useFieldFrame } from './field';
import { Icon } from './Icon';

/** Props of {@link SearchField}. */
export interface SearchFieldProps {
  /** Names the field. It is shown only with `isLabelVisible`. */
  label: string;
  /** Writes the label above the box, as next to filters. */
  isLabelVisible?: boolean;
  /** Name of the button that empties the field. */
  clearLabel: string;
  placeholder?: string;
  value?: string;
  defaultValue?: string;
  onChange?: (value: string) => void;
  onSubmit?: (value: string) => void;
  isDisabled?: boolean;
}

/** A search box with a button that empties it. */
export function SearchField({
  label,
  isLabelVisible = false,
  clearLabel,
  placeholder,
  value,
  defaultValue = '',
  onChange,
  onSubmit,
  isDisabled = false,
}: SearchFieldProps) {
  const { colors } = useTheme();
  const [query, setQuery] = useControllable(value, defaultValue, onChange);
  const [isFocused, setFocused] = useState(false);
  const frame = useFieldFrame({ isFocused, isDisabled });
  return (
    <View style={fieldRoot}>
      {isLabelVisible && <FieldLabel label={label} />}
      <View style={frame}>
        <Icon icon={Search} />
        <TextInput
          accessibilityRole="search"
          accessibilityLabel={label}
          accessibilityState={{ disabled: isDisabled }}
          value={query}
          onChangeText={setQuery}
          onSubmitEditing={() => onSubmit?.(query)}
          returnKeyType="search"
          autoCorrect={false}
          editable={!isDisabled}
          {...(placeholder !== undefined && { placeholder })}
          placeholderTextColor={colors.ink2}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
          style={[
            text.body,
            { flex: 1, minWidth: 0, minHeight: 48, color: colors.ink, lineHeight: undefined },
            // The frame shows the focus.
            Platform.OS === 'web' && ({ outlineWidth: 0 } as object),
          ]}
        />
        {query !== '' && !isDisabled && (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={clearLabel}
            onPress={() => setQuery('')}
            style={({ pressed }) => ({
              width: touchTarget,
              height: touchTarget,
              marginRight: -12,
              alignItems: 'center',
              justifyContent: 'center',
              opacity: pressed ? 0.6 : 1,
            })}
          >
            <Icon icon={X} size="sm" />
          </Pressable>
        )}
      </View>
    </View>
  );
}
