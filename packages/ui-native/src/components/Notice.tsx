import { radius } from '@area/ui-tokens';
import { CircleAlert, Info, type LucideIcon, TriangleAlert, Wrench, X } from 'lucide-react-native';
import { type ReactNode, useEffect } from 'react';
import { AccessibilityInfo, Platform, Pressable, Text, View } from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import { Icon } from './Icon';

const glyphs = { info: Info, warning: TriangleAlert, danger: CircleAlert, maintenance: Wrench };

/** Props of {@link Notice}. */
export type NoticeProps = {
  title: string;
  body?: string;
  kind?: keyof typeof glyphs;
  /** Says more than the kind, such as a lost connection. */
  icon?: LucideIcon;
  /** Shown under the text. */
  action?: ReactNode;
} & ({ onDismiss?: never; dismissLabel?: never } | { onDismiss: () => void; dismissLabel: string });

/** A message about the state of a screen or of the product, such as being offline. */
export function Notice({
  title,
  body,
  kind = 'info',
  icon,
  action,
  onDismiss,
  dismissLabel,
}: NoticeProps) {
  const { colors } = useTheme();
  // Android reads the live region, iOS has to be told.
  useEffect(() => {
    if (Platform.OS !== 'ios') return;
    AccessibilityInfo.announceForAccessibility(body === undefined ? title : `${title}. ${body}`);
  }, [title, body]);
  const looks = {
    info: { ground: colors.s2, ink: colors.ink, glyph: colors.ink },
    warning: { ground: colors.warningSoft, ink: colors.ink, glyph: colors.warning },
    danger: { ground: colors.dangerSoft, ink: colors.ink, glyph: colors.danger },
    maintenance: {
      ground: colors.accentSoft,
      ink: colors.onAccentSoft,
      glyph: colors.onAccentSoft,
    },
  };
  const { ground, ink, glyph } = looks[kind];
  return (
    <View
      accessibilityRole={kind === 'danger' ? 'alert' : 'summary'}
      accessibilityLiveRegion={kind === 'danger' ? 'assertive' : 'polite'}
      style={{
        flexDirection: 'row',
        gap: 14,
        paddingVertical: 18,
        paddingHorizontal: 20,
        borderRadius: radius.card,
        backgroundColor: ground,
      }}
    >
      <View style={{ paddingTop: 2 }}>
        <Icon icon={icon ?? glyphs[kind]} color={glyph} />
      </View>
      <View style={{ flex: 1, alignItems: 'flex-start', gap: 2 }}>
        <Text style={[text.bodyStrong, { color: ink }]}>{title}</Text>
        {body !== undefined && <Text style={[text.body, { color: ink }]}>{body}</Text>}
        {action !== undefined && <View style={{ marginTop: 10 }}>{action}</View>}
      </View>
      {onDismiss && (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={dismissLabel}
          onPress={onDismiss}
          style={{
            width: touchTarget,
            height: touchTarget,
            margin: -10,
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          <Icon icon={X} size="sm" color={ink} />
        </Pressable>
      )}
    </View>
  );
}
