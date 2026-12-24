import type { LucideIcon } from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { Animated, Easing, Image, Platform, Text, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { type Tone, useTheme, useTone } from '../theme';
import { Icon } from './Icon';
import { type Provider, providerLogos } from './ProviderLogo';

const radii = { sm: 16, md: 22, lg: 29 } as const;

/** Props of {@link ServiceDrop}. */
export interface ServiceDropProps {
  /** Two letters of the service. */
  mark: string;
  /** Draws the official logo instead of the letters, on a light drop. */
  provider?: Provider;
  color?: Tone;
  size?: keyof typeof radii;
  icon?: LucideIcon;
  /** The drop wobbles: its step is running. */
  isLive?: boolean;
}

function useWobble(isOn: boolean) {
  const [turn] = useState(() => new Animated.Value(0));
  useEffect(() => {
    if (!isOn) {
      turn.setValue(0);
      return;
    }
    const loop = Animated.loop(
      Animated.timing(turn, {
        toValue: 1,
        duration: 1600,
        easing: Easing.inOut(Easing.ease),
        useNativeDriver: Platform.OS !== 'web',
      }),
    );
    loop.start();
    return () => loop.stop();
  }, [isOn, turn]);
  return {
    transform: [
      {
        scaleX: turn.interpolate({
          inputRange: [0, 0.3, 0.6, 1],
          outputRange: [1, 1.08, 0.95, 1],
        }),
      },
      {
        scaleY: turn.interpolate({
          inputRange: [0, 0.3, 0.6, 1],
          outputRange: [1, 0.93, 1.05, 1],
        }),
      },
    ],
  };
}

/** The mark of a service. It is decorative: write the name of the service next to it. */
export function ServiceDrop({
  mark,
  color = 'off',
  size = 'md',
  icon,
  isLive = false,
  provider,
}: ServiceDropProps) {
  const { isMotionReduced } = useTheme();
  const { tone, side, ink } = useTone(provider ? 'orgeat' : color);
  const wobble = useWobble(isLive && !isMotionReduced);
  const r = radii[size];
  const depth = Math.round(r * 0.11);
  const isFaint = !provider && (color === 'off' || color === 'cassis');
  return (
    <Animated.View
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      style={[{ width: r * 2, height: r * 2 + depth }, wobble]}
    >
      <View
        style={{
          position: 'absolute',
          top: depth,
          width: r * 2,
          height: r * 2,
          borderRadius: r,
          backgroundColor: side,
        }}
      />
      <View
        style={{
          width: r * 2,
          height: r * 2,
          borderRadius: r,
          backgroundColor: tone,
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        {provider ? (
          <Image
            source={providerLogos[provider]}
            resizeMode="contain"
            style={{ width: r * 1.2, height: r * 1.2 }}
          />
        ) : icon ? (
          <Icon icon={icon} size="sm" color={ink} />
        ) : (
          <Text
            allowFontScaling={false}
            style={{ color: ink, fontSize: r * 0.76, fontWeight: '700', letterSpacing: -r * 0.034 }}
          >
            {mark}
          </Text>
        )}
        {/* The reflection: an arc of light on the upper left of the drop. */}
        <Svg width={r * 2} height={r * 2} viewBox="0 0 100 100" style={{ position: 'absolute' }}>
          <Path
            d="M 17 46 A 33 33 0 0 1 42 18"
            stroke="#FFFFFF"
            strokeOpacity={isFaint ? 0.22 : 0.72}
            strokeWidth={Math.max(2, r * 0.085) * (50 / r)}
            strokeLinecap="round"
            fill="none"
          />
        </Svg>
      </View>
    </Animated.View>
  );
}
