import { palette, radius } from '@area/ui-tokens';
import { Check } from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { Animated, Easing, Pressable, Text, View } from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import { useControllable } from './controllable';
import { Icon } from './Icon';

const width = 68;
const knob = 30;
const gap = 4;
/** How much longer the knob gets under the finger. */
const squash = 8;
const travel = width - knob - gap * 2;

/** Props of {@link Switch}. */
export interface SwitchProps {
  /** Says what is switched, such as "Enable Daily digest". */
  label: string;
  /** Writes the label next to the control. Without it the label is only read. */
  showLabel?: boolean;
  isSelected?: boolean;
  defaultSelected?: boolean;
  onChange?: (isSelected: boolean) => void;
  isDisabled?: boolean;
}

/** The two edges of the knob. The leading one leaves fast, the other follows on a spring. */
function useDrop(isOn: boolean) {
  const { isMotionReduced } = useTheme();
  const [left] = useState(() => new Animated.Value(isOn ? gap + travel : gap));
  const [right] = useState(() => new Animated.Value(isOn ? gap : gap + travel));
  useEffect(() => {
    const ends = [
      { edge: left, to: isOn ? gap + travel : gap, isLeading: !isOn },
      { edge: right, to: isOn ? gap : gap + travel, isLeading: isOn },
    ];
    if (isMotionReduced) {
      for (const { edge, to } of ends) edge.setValue(to);
      return;
    }
    const move = Animated.parallel(
      ends.map(({ edge, to, isLeading }) =>
        isLeading
          ? Animated.timing(edge, {
              toValue: to,
              duration: 220,
              easing: Easing.bezier(0.3, 0, 0.1, 1),
              useNativeDriver: false,
            })
          : Animated.spring(edge, {
              toValue: to,
              stiffness: 150,
              damping: 14,
              useNativeDriver: false,
            }),
      ),
    );
    move.start();
    return () => move.stop();
  }, [isOn, isMotionReduced, left, right]);
  return { left, right };
}

/**
 * An immediate on or off. The knob stretches like a drop. On, it turns pistache and shows a tick.
 */
export function Switch({
  label,
  showLabel = false,
  isSelected,
  defaultSelected = false,
  onChange,
  isDisabled = false,
}: SwitchProps) {
  const { colors } = useTheme();
  const [isOn, setOn] = useControllable(isSelected, defaultSelected, onChange);
  const [isPressed, setPressed] = useState(false);
  const edges = useDrop(isOn);
  return (
    <Pressable
      accessibilityRole="switch"
      accessibilityLabel={label}
      accessibilityState={{ checked: isOn, disabled: isDisabled }}
      disabled={isDisabled}
      onPress={() => setOn(!isOn)}
      onPressIn={() => setPressed(true)}
      onPressOut={() => setPressed(false)}
      hitSlop={(touchTarget - 44) / 2}
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        gap: 12,
        minHeight: 44,
        opacity: isDisabled ? 0.45 : 1,
      }}
    >
      <View style={{ width, height: 44, justifyContent: 'center' }}>
        <View
          style={{
            height: 38,
            borderRadius: radius.full,
            backgroundColor: isOn ? palette.cassis : colors.edge,
          }}
        />
        <Animated.View
          style={{
            position: 'absolute',
            top: 7,
            height: knob,
            // The squash goes towards the other side.
            left: isPressed && isOn ? Animated.subtract(edges.left, squash) : edges.left,
            right: isPressed && !isOn ? Animated.subtract(edges.right, squash) : edges.right,
            borderRadius: radius.full,
            backgroundColor: isOn ? palette.pistache : palette.orgeat,
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          {isOn && <Icon icon={Check} size="sm" color={palette.cassis} />}
        </Animated.View>
      </View>
      {showLabel && <Text style={[text.body, { flexShrink: 1, color: colors.ink }]}>{label}</Text>}
    </Pressable>
  );
}
