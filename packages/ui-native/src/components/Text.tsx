import { type ReactNode, useContext } from 'react';
import { Text as NativeText } from 'react-native';
import { text, useTheme } from '../theme';
import { InkContext } from './ink';

const variants = {
  body: text.body,
  strong: text.bodyStrong,
  label: text.label,
  caption: text.caption,
} as const;

/** Props of {@link Text}. */
export interface TextProps {
  children: ReactNode;
  variant?: keyof typeof variants;
  tone?: 'default' | 'muted' | 'danger' | 'success' | 'warning';
  /** Such as the line under a button. */
  isCentered?: boolean;
}

/** Running text in one of the styles of the design. */
export function Text({ children, variant = 'body', tone = 'default', isCentered }: TextProps) {
  const { colors } = useTheme();
  const surfaceInk = useContext(InkContext);
  const inks = {
    default: surfaceInk ?? colors.ink,
    muted: surfaceInk ?? colors.ink2,
    danger: colors.danger,
    success: colors.success,
    warning: colors.warning,
  };
  return (
    <NativeText
      style={[variants[variant], { color: inks[tone] }, isCentered && { textAlign: 'center' }]}
    >
      {children}
    </NativeText>
  );
}
