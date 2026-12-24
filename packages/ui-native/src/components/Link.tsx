import { ExternalLink, type LucideIcon } from 'lucide-react-native';
import { type ReactNode, useContext } from 'react';
import { Linking, Pressable, Text } from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import { Icon } from './Icon';
import { InkContext } from './ink';

/** Props of {@link Link}. */
export type LinkProps = {
  href: string;
  children: ReactNode;
  /** Before the words. Decorative. */
  icon?: LucideIcon;
  /** Takes the press instead of opening `href`, for a screen of the app. */
  onPress?: () => void;
  /** Inside a `Text`: takes the size of the sentence around it. No icon there. */
  isInline?: boolean;
} & (
  | { external?: false; newTabLabel?: string }
  | {
      /** Leaves the app. */
      external: boolean;
      /** Read after the link text, such as "opens in the browser". */
      newTabLabel: string;
    }
);

/** A navigation that stands on its own, such as in a list or under a form. */
export function Link(props: LinkProps) {
  const { href, children, icon, onPress, external, newTabLabel, isInline = false } = props;
  const { colors } = useTheme();
  const ink = useContext(InkContext) ?? colors.ink;
  const open = onPress ?? (() => void Linking.openURL(href));
  const underline = { textDecorationLine: 'underline', textDecorationColor: colors.edge } as const;
  // A target in the middle of a sentence is as tall as its line, as WCAG allows.
  if (isInline) {
    return (
      <Text
        accessibilityRole="link"
        {...(external && { accessibilityHint: newTabLabel })}
        onPress={open}
        style={[underline, { color: ink }]}
      >
        {children}
      </Text>
    );
  }
  return (
    <Pressable
      accessibilityRole="link"
      {...(external && { accessibilityHint: newTabLabel })}
      onPress={open}
      style={({ pressed }) => ({
        flexDirection: 'row',
        alignItems: 'center',
        alignSelf: 'flex-start',
        gap: 4,
        minHeight: touchTarget,
        opacity: pressed ? 0.6 : 1,
      })}
    >
      {icon && <Icon icon={icon} size="sm" color={ink} />}
      <Text style={[text.label, underline, { flexShrink: 1, color: ink }]}>{children}</Text>
      {external && <Icon icon={ExternalLink} size="sm" color={ink} />}
    </Pressable>
  );
}
