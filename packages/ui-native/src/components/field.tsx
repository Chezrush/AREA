import { CircleAlert } from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { AccessibilityInfo, Animated, Platform, Text, View, type ViewStyle } from 'react-native';
import { text, useTheme } from '../theme';
import { Icon } from './Icon';

/** The parts shared by the fields. They are not part of the public API. */
export const fieldRoot: ViewStyle = { gap: 7, minWidth: 0 };

/** Props every field has around its control. */
export interface FieldTextProps {
  label: string;
  /** Help written under the control. */
  hint?: string;
  /** What is wrong and how to fix it. The field is invalid while it is set. */
  error?: string;
}

interface FrameState {
  isFocused?: boolean;
  isInvalid?: boolean;
  isDisabled?: boolean;
}

const inset = 16;

/** The frame of a field. Its border thickens without moving the content. */
export function useFieldFrame({ isFocused, isInvalid, isDisabled }: FrameState): ViewStyle {
  const { colors } = useTheme();
  const borderWidth = isInvalid ? (isFocused ? 3 : 2) : isFocused ? 2.5 : 1;
  const borderColor = isDisabled
    ? colors.line
    : isInvalid
      ? colors.danger
      : isFocused
        ? colors.ink
        : colors.edge;
  return {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    minHeight: 52,
    borderRadius: 18,
    borderWidth,
    borderColor,
    paddingHorizontal: inset - borderWidth,
    backgroundColor: isDisabled ? colors.s2 : colors.s1,
  };
}

/** A field that turns invalid shakes once. */
export function useShake(isOn: boolean) {
  const { isMotionReduced } = useTheme();
  const [x] = useState(() => new Animated.Value(0));
  useEffect(() => {
    if (!isOn || isMotionReduced) return;
    const shake = Animated.sequence(
      [-8, 7, -5, 3, 0].map((toValue) =>
        Animated.timing(x, { toValue, duration: 100, useNativeDriver: Platform.OS !== 'web' }),
      ),
    );
    shake.start();
    return () => {
      shake.stop();
      x.setValue(0);
    };
  }, [isOn, isMotionReduced, x]);
  return { transform: [{ translateX: x }] };
}

export function FieldLabel({ label, note }: { label: string; note?: string | undefined }) {
  const { colors } = useTheme();
  const written = <Text style={[text.label, { color: colors.ink }]}>{label}</Text>;
  if (note === undefined) return written;
  return (
    <View style={{ flexDirection: 'row', flexWrap: 'wrap', columnGap: 6 }}>
      {written}
      <Text style={[text.label, { color: colors.ink2 }]}>{note}</Text>
    </View>
  );
}

export function FieldNotes({
  hint,
  error,
}: {
  hint?: string | undefined;
  error?: string | undefined;
}) {
  const { colors } = useTheme();
  // Android reads the live region, iOS has to be told.
  useEffect(() => {
    if (error !== undefined && Platform.OS === 'ios') {
      AccessibilityInfo.announceForAccessibility(error);
    }
  }, [error]);
  return (
    <>
      {hint !== undefined && <Text style={[text.caption, { color: colors.ink2 }]}>{hint}</Text>}
      {error !== undefined && (
        <View
          accessibilityLiveRegion="polite"
          style={{ flexDirection: 'row', alignItems: 'flex-start', gap: 7 }}
        >
          <Icon icon={CircleAlert} size="sm" color={colors.danger} />
          <Text style={[text.label, { flex: 1, color: colors.danger }]}>{error}</Text>
        </View>
      )}
    </>
  );
}
