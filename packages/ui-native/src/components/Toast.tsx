import { radius, space } from '@area/ui-tokens';
import { CircleAlert, CircleCheck, Info, X } from 'lucide-react-native';
import { useEffect, useSyncExternalStore } from 'react';
import { AccessibilityInfo, Animated, Pressable, Text, View } from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import { Icon } from './Icon';
import { spring, useEntrance } from './motion';
import type { QueuedToast, Toasts } from './toasts';

const glyphs = { info: Info, success: CircleCheck, error: CircleAlert };

/** Props of {@link ToastRegion}. */
export interface ToastRegionProps {
  toasts: Toasts;
  /** Names the region. */
  label: string;
  closeLabel: string;
  /** Distance to the bottom of the screen, enough to clear the TabBar by default. */
  bottomOffset?: number;
}

function Toast({
  toast,
  toasts,
  closeLabel,
}: {
  toast: QueuedToast;
  toasts: Toasts;
  closeLabel: string;
}) {
  const { colors } = useTheme();
  const progress = useEntrance(460, 0, spring);
  useEffect(() => {
    AccessibilityInfo.announceForAccessibility(toast.message);
  }, [toast.message]);
  const button = {
    minHeight: touchTarget,
    minWidth: touchTarget,
    borderRadius: radius.full,
    alignItems: 'center',
    justifyContent: 'center',
  } as const;
  const { action } = toast;
  return (
    <Animated.View
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        gap: 10,
        maxWidth: '100%',
        paddingVertical: 2,
        paddingRight: 2,
        paddingLeft: space['4'],
        borderRadius: 28,
        backgroundColor: colors.ink,
        boxShadow: colors.shadowFloat,
        opacity: progress,
        transform: [
          { translateY: progress.interpolate({ inputRange: [0, 1], outputRange: [24, 0] }) },
        ],
      }}
    >
      <Icon icon={glyphs[toast.kind ?? 'info']} color={colors.ground} />
      <Text style={[text.label, { flexShrink: 1, fontWeight: '600', color: colors.ground }]}>
        {toast.message}
      </Text>
      {action && (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={action.label}
          onPress={() => {
            action.onPress();
            toasts.close(toast.key);
          }}
          style={[button, { paddingHorizontal: space['3'] }]}
        >
          <Text style={[text.label, { textDecorationLine: 'underline', color: colors.ground }]}>
            {action.label}
          </Text>
        </Pressable>
      )}
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={closeLabel}
        onPress={() => toasts.close(toast.key)}
        style={button}
      >
        <Icon icon={X} size="sm" color={colors.ground} />
      </Pressable>
    </Animated.View>
  );
}

/** Where toasts appear. Put one in the application, above its screens. */
export function ToastRegion({ toasts, label, closeLabel, bottomOffset = 112 }: ToastRegionProps) {
  const visible = useSyncExternalStore(toasts.subscribe, toasts.visible, toasts.visible);
  if (visible.length === 0) return null;
  return (
    <View
      accessibilityLabel={label}
      accessibilityLiveRegion="polite"
      pointerEvents="box-none"
      style={{
        position: 'absolute',
        left: space['4'],
        right: space['4'],
        bottom: bottomOffset,
        alignItems: 'center',
        gap: space['2'],
      }}
    >
      {visible.map((toast) => (
        <Toast key={toast.key} toast={toast} toasts={toasts} closeLabel={closeLabel} />
      ))}
    </View>
  );
}
