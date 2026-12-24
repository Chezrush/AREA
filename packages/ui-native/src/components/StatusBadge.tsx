import { palette, radius, space } from '@area/ui-tokens';
import { LoaderCircle, type LucideIcon } from 'lucide-react-native';
import { useContext, useEffect, useState } from 'react';
import { Animated, Easing, Platform, Text, View } from 'react-native';
import { useTheme } from '../theme';
import { Icon } from './Icon';
import { AreaBlockContext, BareContext, InkContext } from './ink';
import { useSpin } from './spin';

/** The looks of {@link StatusBadge}. */
export type StatusKind = 'ok' | 'neutral' | 'live' | 'warn' | 'bad' | 'ink';

/** Props of {@link StatusBadge}. */
export interface StatusBadgeProps {
  kind: StatusKind;
  /** A state is always an icon and a word, never a colour alone. The loader spins. */
  icon: LucideIcon;
  label: string;
  /** Written without its chip, as the state at the end of a row. */
  isBare?: boolean;
}

/** The tick of a success pops in once. */
function usePop(isOn: boolean) {
  const { isMotionReduced } = useTheme();
  const [scale] = useState(() => new Animated.Value(1));
  useEffect(() => {
    if (!isOn || isMotionReduced) return;
    scale.setValue(0.4);
    const pop = Animated.timing(scale, {
      toValue: 1,
      duration: 460,
      delay: 240,
      easing: Easing.out(Easing.back(2)),
      useNativeDriver: Platform.OS !== 'web',
    });
    pop.start();
    return () => pop.stop();
  }, [isOn, isMotionReduced, scale]);
  return { transform: [{ scale }] };
}

/** The state of an AREA, a run or a connection. */
export function StatusBadge({ kind, icon, label, isBare: asked = false }: StatusBadgeProps) {
  const { colors } = useTheme();
  const isInBlock = useContext(AreaBlockContext);
  const surfaceInk = useContext(InkContext);
  const bare = useContext(BareContext);
  const spin = useSpin(icon === LoaderCircle);
  const pop = usePop(kind === 'ok');
  const cassis = { ground: palette.cassis, ink: palette.orgeat };
  // The chips of the boards: only the states that move or ask for something take a syrup.
  const calm = { ground: colors.s2, ink: colors.ink };
  const looks = {
    ok: calm,
    neutral: calm,
    live: { ground: palette.pistache, ink: palette.cassis },
    warn: { ground: palette.orgeat, ink: palette.cassis },
    bad: { ground: palette.grenadine, ink: palette.cassis },
    ink: cassis,
  };
  // Inside a block of an AREA a calm state is written bare, a running one stays pistache and the
  // others are in cassis. Lists of runs and steps write the calm ones bare too.
  const isCalm = kind === 'ok' || kind === 'neutral';
  const isBare =
    asked || (isCalm && (isInBlock || bare === 'calm')) || (kind === 'ok' && bare === 'ok');
  const { ground, ink } = isBare
    ? { ground: 'transparent', ink: surfaceInk ?? (isInBlock ? palette.cassis : colors.ink) }
    : isInBlock && kind !== 'live'
      ? cassis
      : looks[kind];
  return (
    <View
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        alignSelf: 'flex-start',
        maxWidth: '100%',
        gap: 6,
        minHeight: 30,
        paddingVertical: space['1'],
        paddingLeft: isBare ? 0 : 9,
        paddingRight: isBare ? 0 : space['3'],
        borderRadius: radius.full,
        backgroundColor: ground,
        // The outline of a waiting state, drawn inwards in the design.
        borderWidth: kind === 'warn' && !isInBlock && !isBare ? 1.5 : 0,
        borderColor: palette.cassis,
      }}
    >
      <Animated.View style={icon === LoaderCircle ? spin : pop}>
        <Icon icon={icon} size="sm" color={ink} />
      </Animated.View>
      <Text
        style={{
          flexShrink: 1,
          color: ink,
          fontSize: 14,
          lineHeight: 17,
          fontWeight: '600',
        }}
      >
        {label}
      </Text>
    </View>
  );
}
