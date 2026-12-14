import { useId } from 'react';
import { StyleSheet, Text, TextInput, type TextInputProps, View } from 'react-native';

import { tokens } from '@/theme/tokens';

/** Props of {@link TextField}. */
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
    | 'returnKeyType'
    | 'editable'
  > {
  /** Visible label above the field, also its accessible name. */
  label: string;
  /** Help text under the field, read after the label. */
  hint?: string;
}

/** Text input with a visible label and an optional hint, at least 48 dp high. */
export function TextField({ label, hint, ...input }: TextFieldProps) {
  const labelId = useId();

  return (
    <View style={styles.field}>
      <Text nativeID={labelId} style={styles.label}>
        {label}
      </Text>
      <TextInput
        {...input}
        accessibilityLabel={label}
        accessibilityLabelledBy={labelId}
        {...(hint ? { accessibilityHint: hint } : {})}
        placeholderTextColor={tokens.colorTextMuted}
        style={styles.input}
      />
      {hint ? <Text style={styles.hint}>{hint}</Text> : null}
    </View>
  );
}

const styles = StyleSheet.create({
  field: { gap: tokens.space2 },
  label: { color: tokens.colorText, fontSize: tokens.fontSizeMd, fontWeight: '600' },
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
  hint: { color: tokens.colorTextMuted, fontSize: tokens.fontSizeSm },
});
