import { useId } from 'react';
import { StyleSheet, Text, TextInput, type TextInputProps, View } from 'react-native';

import { tokens } from '@/theme/tokens';

/** Props of {@link TextField}: `label`, `description` and `error` as on the web client. */
export interface TextFieldProps
  extends Pick<
    TextInputProps,
    | 'value'
    | 'onChangeText'
    | 'onSubmitEditing'
    | 'placeholder'
    | 'keyboardType'
    | 'autoCapitalize'
    | 'autoCorrect'
    | 'autoComplete'
    | 'textContentType'
    | 'secureTextEntry'
    | 'returnKeyType'
    | 'editable'
    | 'autoFocus'
  > {
  /** Visible label above the field, also its accessible name. */
  label: string;
  /** Help shown above the input. */
  description?: string | undefined;
  /** Error shown under the input; the field is then marked invalid. */
  error?: string | undefined;
}

/**
 * Text input with its label, its help and its error. Screen readers read the label as the name,
 * then the error and the help.
 */
export function TextField({ label, description, error, ...input }: TextFieldProps) {
  const labelId = useId();
  const hint = [error, description].filter(Boolean).join('. ');

  return (
    <View style={styles.field}>
      <Text nativeID={labelId} style={styles.label}>
        {label}
      </Text>
      {description ? <Text style={styles.description}>{description}</Text> : null}
      <TextInput
        {...input}
        accessibilityLabel={label}
        accessibilityLabelledBy={labelId}
        {...(hint ? { accessibilityHint: hint } : {})}
        placeholderTextColor={tokens.colorTextMuted}
        style={[styles.input, error ? styles.invalid : null]}
      />
      {error ? (
        <Text accessibilityLiveRegion="polite" style={styles.error}>
          <Text importantForAccessibility="no">⚠ </Text>
          {error}
        </Text>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  field: { gap: tokens.space2 },
  label: { color: tokens.colorText, fontSize: tokens.fontSizeMd, fontWeight: '600' },
  description: { color: tokens.colorTextMuted, fontSize: tokens.fontSizeSm },
  input: {
    minHeight: tokens.targetMin,
    paddingHorizontal: tokens.space3,
    borderWidth: 1,
    borderColor: tokens.colorTextMuted,
    borderRadius: tokens.radiusSm,
    backgroundColor: tokens.colorBackground,
    color: tokens.colorText,
    fontSize: tokens.fontSizeMd,
  },
  // Invalid shows as a thicker accent border, plus the icon and the text of the error.
  invalid: { borderWidth: 2, borderColor: tokens.colorAccent },
  error: { color: tokens.colorText, fontSize: tokens.fontSizeSm },
});
