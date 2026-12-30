import { size as heights, palette, radius, space } from '@area/ui-tokens';
import type { LucideIcon } from 'lucide-react-native';
import { type ReactNode, useContext, useEffect } from 'react';
import { AccessibilityInfo, Animated, Linking, Pressable, Text, View } from 'react-native';
import { touchTarget, useTheme } from '../theme';
import { Icon } from './Icon';
import { InkContext } from './ink';
import { usePress } from './press';
import { Spinner } from './Spinner';

/** Props of {@link Button}. */
export type ButtonProps = {
  label: string;
  /** The name read instead of the label. It holds the label: "Delete My phone" for "Delete". */
  'aria-label'?: string;
  /** A lighter precision after the label, such as the step a run is at. */
  detail?: string;
  /** `cassis` is the dark pill of the boards, the same in both themes. */
  variant?: 'primary' | 'ink' | 'line' | 'soft' | 'danger' | 'cassis';
  size?: 'md' | 'sm';
  icon?: LucideIcon;
  /** A mark before the label, such as the ServiceDrop of a provider. Decorative. */
  leading?: ReactNode;
  iconPosition?: 'start' | 'end';
  /** Takes the whole width, as the submit button of a form. */
  isFullWidth?: boolean;
} & (
  | ({
      href?: never;
      onPress?: () => void;
      isDisabled?: boolean;
      /** Read after the name, such as why the button cannot be used. */
      accessibilityHint?: string;
    } & Pending)
  | {
      /** Makes the button a link that looks like a button. */
      href: string;
      onPress?: never;
      isDisabled?: boolean;
      isPending?: never;
      pendingLabel?: never;
      accessibilityHint?: never;
    }
);

type Pending =
  | { isPending?: false; pendingLabel?: string }
  | {
      /** Keeps the button focusable and ignores presses while an action runs. */
      isPending: boolean;
      /** Announced while pending. */
      pendingLabel: string;
    };

/** The main control for an action, or for a navigation that must stand out. */
export function Button(props: ButtonProps) {
  const {
    label,
    detail,
    icon,
    leading,
    iconPosition = 'start',
    variant = 'primary',
    size = 'md',
  } = props;
  const { isDisabled = false, isPending = false, href, onPress } = props;
  const { colors } = useTheme();
  const surfaceInk = useContext(InkContext);
  const press = usePress();
  const waiting = props.isPending ? props.pendingLabel : undefined;
  useEffect(() => {
    if (waiting !== undefined) AccessibilityInfo.announceForAccessibility(waiting);
  }, [waiting]);
  // On a syrup, the solid dark button keeps the writing of that surface in both themes: cassis on
  // every syrup, as the call to action of a block.
  const onSurface = surfaceInk ?? colors.ink;
  const inked = surfaceInk
    ? { ground: surfaceInk, ink: surfaceInk === palette.cassis ? palette.orgeat : palette.cassis }
    : { ground: colors.ink, ink: colors.ground };
  const looks = {
    primary: { ground: colors.accent, ink: colors.onAccent },
    ink: inked,
    line: { ground: 'transparent', ink: onSurface },
    soft: { ground: colors.s2, ink: colors.ink },
    danger: { ground: palette.grenadine, ink: palette.cassis },
    cassis: { ground: palette.cassis, ink: palette.orgeat },
  };
  const { ground, ink } = isDisabled ? { ground: colors.s2, ink: colors.ink2 } : looks[variant];
  const fontSize = size === 'md' ? 18 : 16;
  const glyph = icon && <Icon icon={icon} size={size === 'md' ? 'md' : 'sm'} color={ink} />;
  return (
    <Animated.View
      style={[
        press.style,
        { alignSelf: props.isFullWidth ? 'stretch' : 'flex-start' },
        // A button that waits for its action fades: it cannot be pressed again.
        isPending && { opacity: 0.8 },
      ]}
    >
      <Pressable
        accessibilityRole={href === undefined ? 'button' : 'link'}
        accessibilityLabel={
          props['aria-label'] ?? (detail === undefined ? label : `${label}, ${detail}`)
        }
        accessibilityState={{ disabled: isDisabled, busy: isPending }}
        // The button says the wait itself: the spinner is hidden, or Android would stop on it too.
        {...(waiting !== undefined && { accessibilityValue: { text: waiting } })}
        {...(props.accessibilityHint !== undefined && {
          accessibilityHint: props.accessibilityHint,
        })}
        disabled={isDisabled}
        onPress={() => {
          if (isPending) return;
          if (href === undefined) onPress?.();
          else void Linking.openURL(href);
        }}
        onPressIn={press.onPressIn}
        onPressOut={press.onPressOut}
        style={{
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: 'center',
          gap: 10,
          minHeight: size === 'md' ? heights.cta : Math.max(46, touchTarget),
          paddingHorizontal: size === 'md' ? space['5'] : 20,
          paddingVertical: size === 'md' ? space['3'] : space['2'],
          borderRadius: radius.full,
          backgroundColor: ground,
          borderWidth: variant === 'line' && !isDisabled ? 2 : 0,
          borderColor: ink,
        }}
      >
        {props.isPending && (
          <View accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
            <Spinner size="sm" color={ink} label={props.pendingLabel} />
          </View>
        )}
        {leading !== undefined && (
          <View accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
            {leading}
          </View>
        )}
        {iconPosition === 'start' && glyph}
        <Text
          style={{
            flexShrink: 1,
            textAlign: 'center',
            color: ink,
            fontSize,
            lineHeight: Math.round(fontSize * 1.2),
            fontWeight: '700',
            letterSpacing: fontSize * -0.02,
          }}
        >
          {label}
          {detail !== undefined && (
            <Text style={{ fontSize: 14, fontWeight: '500' }}>{` · ${detail}`}</Text>
          )}
        </Text>
        {iconPosition === 'end' && glyph}
      </Pressable>
    </Animated.View>
  );
}
