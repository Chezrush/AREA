import { palette, radius, space } from '@area/ui-tokens';
import type { LucideIcon } from 'lucide-react-native';
import { useContext } from 'react';
import { Animated, Easing, Text, View } from 'react-native';
import { text, useTheme } from '../theme';
import { Icon } from './Icon';
import { InkContext } from './ink';
import { useEntrance } from './motion';

/** Props of {@link Meter}. */
export interface MeterProps {
  label: string;
  value: number;
  /** 100 by default. */
  max?: number;
  /** Replaces the percentage, such as "3 of 5". */
  valueLabel?: string;
  /** The label says it all: the value is read, not written. */
  isValueHidden?: boolean;
  /** Before the label, such as an hourglass. Decorative. */
  icon?: LucideIcon;
  /** `danger` when the quantity is running out: say it in the label too. */
  tone?: 'default' | 'danger';
}

const enter = Easing.bezier(0.16, 1, 0.3, 1);

/** A quantity within a known range. */
export function Meter(props: MeterProps) {
  const { label, value, max = 100, valueLabel, isValueHidden, icon, tone = 'default' } = props;
  const { colors } = useTheme();
  const surfaceInk = useContext(InkContext);
  const ink = surfaceInk ?? colors.ink;
  const share = max > 0 ? Math.min(1, Math.max(0, value / max)) : 0;
  const shown = valueLabel ?? `${Math.round(share * 100)}%`;
  const grow = useEntrance(720, 160, enter);
  const line = [text.label, { color: ink }];
  return (
    <View
      accessible
      accessibilityRole="progressbar"
      accessibilityLabel={label}
      accessibilityValue={{ min: 0, max, now: value, text: shown }}
      style={{ alignSelf: 'stretch', gap: space['2'] }}
    >
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: space['3'] }}>
        <View style={{ flexDirection: 'row', flexShrink: 1, gap: 6, alignItems: 'center' }}>
          {icon && <Icon icon={icon} size="sm" color={ink} />}
          <Text style={[line, { flexShrink: 1 }]}>{label}</Text>
        </View>
        {!isValueHidden && <Text style={[line, { fontVariant: ['tabular-nums'] }]}>{shown}</Text>}
      </View>
      <View
        style={{
          height: 8,
          borderRadius: radius.chip,
          backgroundColor: colors.s2,
          overflow: 'hidden',
        }}
      >
        <Animated.View
          testID="fill"
          style={{
            width: `${share * 100}%`,
            height: 8,
            borderRadius: radius.chip,
            backgroundColor: tone === 'danger' ? palette.grenadine : ink,
            transformOrigin: 'left',
            transform: [{ scaleX: grow }],
          }}
        />
      </View>
    </View>
  );
}
