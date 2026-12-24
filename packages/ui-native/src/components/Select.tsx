import { radius, space } from '@area/ui-tokens';
import { ChevronDown, type LucideIcon } from 'lucide-react-native';
import { useState } from 'react';
import { Animated, Modal, Platform, Pressable, ScrollView, Text, View } from 'react-native';
import { text, useTheme } from '../theme';
import { Button } from './Button';
import { useControllable } from './controllable';
import {
  FieldLabel,
  FieldNotes,
  type FieldTextProps,
  fieldRoot,
  useFieldFrame,
  useShake,
} from './field';
import { Icon } from './Icon';
import type { Option } from './options';
import { RadioRow } from './RadioRow';

/** Props of {@link Select}. */
export interface SelectProps extends FieldTextProps {
  options: readonly Option[];
  /** Shown while nothing is chosen. */
  placeholder: string;
  /** Decorative icon before the value. */
  icon?: LucideIcon;
  /** Id of the chosen option, when the parent holds it. */
  value?: string | null;
  defaultValue?: string;
  onChange?: (value: string) => void;
  isDisabled?: boolean;
  /** Adds a button that closes the list without choosing. */
  cancelLabel?: string;
}

/** A single choice in a list that opens: a sheet on iOS, a dialog on Android. */
export function Select({
  label,
  hint,
  error,
  options,
  placeholder,
  icon,
  value,
  defaultValue,
  onChange,
  isDisabled = false,
  cancelLabel,
}: SelectProps) {
  const { colors, isMotionReduced } = useTheme();
  const [isOpen, setOpen] = useState(false);
  const [chosen, choose] = useControllable<string | null>(value, defaultValue ?? null, (next) => {
    if (next !== null) onChange?.(next);
  });
  const isInvalid = error !== undefined;
  const frame = useFieldFrame({ isFocused: isOpen, isInvalid, isDisabled });
  const shake = useShake(isInvalid);
  const current = options.find((option) => option.id === chosen)?.label;
  const help = error ?? hint;
  const isSheet = Platform.OS !== 'android';
  const close = () => setOpen(false);
  return (
    <View style={fieldRoot}>
      <FieldLabel label={label} />
      <Animated.View style={shake}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={label}
          accessibilityValue={{ text: current ?? placeholder }}
          {...(help !== undefined && { accessibilityHint: help })}
          accessibilityState={{ disabled: isDisabled, expanded: isOpen }}
          disabled={isDisabled}
          onPress={() => setOpen(true)}
          style={frame}
        >
          {icon && <Icon icon={icon} />}
          <Text
            numberOfLines={1}
            style={[
              text.body,
              { flex: 1, color: current && !isDisabled ? colors.ink : colors.ink2 },
            ]}
          >
            {current ?? placeholder}
          </Text>
          <Icon icon={ChevronDown} size="sm" />
        </Pressable>
      </Animated.View>
      <FieldNotes hint={hint} error={error} />
      <Modal
        visible={isOpen}
        transparent
        animationType={isMotionReduced ? 'none' : isSheet ? 'slide' : 'fade'}
        onRequestClose={close}
      >
        <View
          style={{
            flex: 1,
            justifyContent: isSheet ? 'flex-end' : 'center',
            padding: isSheet ? 0 : space['5'],
          }}
        >
          <Pressable
            accessible={false}
            importantForAccessibility="no"
            onPress={close}
            style={{
              position: 'absolute',
              top: 0,
              bottom: 0,
              left: 0,
              right: 0,
              backgroundColor: colors.scrim,
            }}
          />
          <View
            accessibilityViewIsModal
            onAccessibilityEscape={close}
            style={{
              maxHeight: '80%',
              padding: space['5'],
              gap: space['3'],
              backgroundColor: colors.s1,
              borderTopLeftRadius: radius.panel,
              borderTopRightRadius: radius.panel,
              borderBottomLeftRadius: isSheet ? 0 : radius.panel,
              borderBottomRightRadius: isSheet ? 0 : radius.panel,
            }}
          >
            <Text accessibilityRole="header" style={[text.title3, { color: colors.ink }]}>
              {label}
            </Text>
            <ScrollView accessibilityRole="radiogroup">
              {options.map((option) => (
                <RadioRow
                  key={option.id}
                  option={option}
                  isSelected={chosen === option.id}
                  onPress={() => {
                    close();
                    if (chosen !== option.id) choose(option.id);
                  }}
                />
              ))}
            </ScrollView>
            {cancelLabel !== undefined && (
              <Button label={cancelLabel} variant="soft" size="sm" isFullWidth onPress={close} />
            )}
          </View>
        </View>
      </Modal>
    </View>
  );
}
