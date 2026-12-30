import type { LucideIcon } from 'lucide-react-native';
import { type ReactNode, useState } from 'react';
import { Animated, Platform, TextInput, type TextInputProps, View } from 'react-native';
import { text, useTheme } from '../theme';
import {
  FieldLabel,
  FieldNotes,
  type FieldTextProps,
  fieldRoot,
  useFieldFrame,
  useShake,
} from './field';
import { Icon } from './Icon';

const keyboards = {
  text: 'default',
  email: 'email-address',
  password: 'default',
  url: 'url',
  tel: 'phone-pad',
  number: 'numeric',
} as const satisfies Record<string, TextInputProps['keyboardType']>;

type Required =
  | { isRequired?: false; requiredLabel?: never }
  | {
      isRequired: boolean;
      /** Such as "required": written after the label and read with it. */
      requiredLabel: string;
    };

/** Props of {@link TextField}. */
export type TextFieldProps = FieldTextProps &
  Required & {
    value?: string;
    defaultValue?: string;
    onChange?: (value: string) => void;
    onBlur?: () => void;
    /** The return key of the keyboard, such as to send the form from its last field. */
    onSubmit?: () => void;
    /** What the return key says. */
    returnKey?: 'done' | 'go' | 'next' | 'search' | 'send';
    /** Chooses the keyboard; `password` hides the text. */
    type?: keyof typeof keyboards;
    autoComplete?: TextInputProps['autoComplete'];
    /** Capitals written by the keyboard, for a value that is not a sentence. It is not corrected. */
    autoCapitalize?: 'none' | 'characters';
    /** Takes the focus when it appears, for the only field of a step. */
    autoFocus?: boolean;
    isDisabled?: boolean;
    isReadOnly?: boolean;
    placeholder?: string;
    /** Decorative icon before the text. */
    icon?: LucideIcon;
    /** A control after the text, such as a ToolButton. */
    action?: ReactNode;
    /** A control at the end of the label line, such as a ToolButton that inserts a value. */
    labelAction?: ReactNode;
    /** Several lines of text. */
    isMultiline?: boolean;
  };

/** A labelled text input, of one line or several. */
export function TextField({
  label,
  hint,
  error,
  value,
  defaultValue,
  onChange,
  onBlur,
  onSubmit,
  returnKey,
  type = 'text',
  autoComplete,
  autoCapitalize,
  autoFocus = false,
  isRequired = false,
  requiredLabel,
  isDisabled = false,
  isReadOnly = false,
  placeholder,
  icon,
  action,
  labelAction,
  isMultiline = false,
}: TextFieldProps) {
  const { colors } = useTheme();
  const [isFocused, setFocused] = useState(false);
  const isInvalid = error !== undefined;
  const frame = useFieldFrame({ isFocused, isInvalid, isDisabled });
  const shake = useShake(isInvalid);
  const help = error ?? hint;
  // React Native has no required state: the word says it.
  const note = isRequired ? requiredLabel : undefined;
  return (
    <View style={fieldRoot}>
      {labelAction === undefined ? (
        <FieldLabel label={label} note={note} />
      ) : (
        <View
          style={{
            flexDirection: 'row',
            flexWrap: 'wrap',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 8,
          }}
        >
          <FieldLabel label={label} note={note} />
          {labelAction}
        </View>
      )}
      <Animated.View
        style={[
          frame,
          shake,
          isMultiline && { minHeight: 112, alignItems: 'flex-start', paddingVertical: 10 },
          // The control has its own target: it sits closer to the edge.
          action !== undefined && { paddingRight: 4 },
        ]}
      >
        {icon && <Icon icon={icon} color={isDisabled ? colors.ink2 : colors.ink} />}
        <TextInput
          accessibilityLabel={note === undefined ? label : `${label}, ${note}`}
          {...(help !== undefined && { accessibilityHint: help })}
          accessibilityState={{ disabled: isDisabled }}
          {...(value !== undefined && { value })}
          {...(defaultValue !== undefined && { defaultValue })}
          {...(onChange && { onChangeText: onChange })}
          {...(onSubmit && { onSubmitEditing: () => onSubmit() })}
          {...(returnKey !== undefined && { returnKeyType: returnKey })}
          {...(autoComplete !== undefined && { autoComplete })}
          {...(placeholder !== undefined && { placeholder })}
          placeholderTextColor={colors.ink2}
          editable={!isDisabled && !isReadOnly}
          secureTextEntry={type === 'password'}
          keyboardType={keyboards[type]}
          {...((type === 'email' ||
            type === 'password' ||
            type === 'url' ||
            // A password shown as text is still written as it is.
            autoComplete?.endsWith('password')) && {
            autoCapitalize: 'none' as const,
            autoCorrect: false,
          })}
          {...(autoCapitalize !== undefined && { autoCapitalize, autoCorrect: false })}
          autoFocus={autoFocus}
          multiline={isMultiline}
          onFocus={() => setFocused(true)}
          onBlur={() => {
            setFocused(false);
            onBlur?.();
          }}
          style={[
            text.body,
            {
              flex: 1,
              minWidth: 0,
              color: isDisabled ? colors.ink2 : colors.ink,
              // One line is centred by the box, not by its own line height.
              ...(isMultiline ? { minHeight: 90, textAlignVertical: 'top' } : { minHeight: 48 }),
            },
            !isMultiline && { lineHeight: undefined },
            // The frame shows the focus.
            Platform.OS === 'web' && ({ outlineWidth: 0 } as object),
          ]}
        />
        {action}
      </Animated.View>
      <FieldNotes hint={hint} error={error} />
    </View>
  );
}
