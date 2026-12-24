import { radius } from '@area/ui-tokens';
import { CircleAlert, type LucideIcon } from 'lucide-react-native';
import { type ReactNode, useEffect, useState } from 'react';
import {
  AccessibilityInfo,
  Animated,
  Easing,
  Platform,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import { poster, text, useTheme, useTone } from '../theme';
import { burst, Drop } from './Celebration';
import { Icon } from './Icon';
import { AreaBlockContext, InkContext } from './ink';
import { nativeDriver, softSpring, spring, useEntrance } from './motion';
import { Pour } from './Pour';
import type { Provider } from './ProviderLogo';
import { ServiceDrop } from './ServiceDrop';
import { StatusBadge } from './StatusBadge';

/** Props of {@link ServiceCard}. */
export interface ServiceCardProps {
  name: string;
  /** The account that is linked. */
  account: string;
  /** Two letters of the service. */
  mark: string;
  provider?: Provider;
  /** `attention` asks to sign in again, `connected` is fine. */
  state: 'attention' | 'connected';
  /** The state in words, with its icon. */
  status: { icon: LucideIcon; label: string };
  /** What happened, or what waits. */
  message: string;
  /** Such as a button that reconnects the service. */
  action?: ReactNode;
  /** Why the connection did not work, written under the card without any motion. */
  error?: string;
  /** It has just been connected: the colour pours, the drop falls back and the message is read. */
  isFresh?: boolean;
}

/** The colour that fades in place of the pour when motion is reduced. */
function Fade({ color }: { color: string }) {
  const [opacity] = useState(() => new Animated.Value(0));
  useEffect(() => {
    Animated.timing(opacity, {
      toValue: 1,
      duration: 150,
      easing: Easing.linear,
      useNativeDriver: nativeDriver,
    }).start();
  }, [opacity]);
  return (
    <Animated.View
      pointerEvents="none"
      style={[StyleSheet.absoluteFill, { backgroundColor: color, opacity }]}
    />
  );
}

function Card(props: ServiceCardProps) {
  const { name, account, mark, provider, state, status, message, action, isFresh } = props;
  const { isMotionReduced } = useTheme();
  const attention = useTone('grenadine');
  const fine = useTone('pistache');
  const isFine = state === 'connected';
  const isMoving = isFresh === true && isFine && !isMotionReduced;
  const { ink } = isFine ? fine : attention;
  const fall = useEntrance(900, 0, spring);
  const rise = useEntrance(900, 70, softSpring);
  useEffect(() => {
    // iOS has to be told; Android reads the live region.
    if (isFresh && Platform.OS === 'ios') AccessibilityInfo.announceForAccessibility(message);
  }, [isFresh, message]);
  return (
    <View
      testID="service-card"
      accessibilityLabel={name}
      style={{
        borderRadius: radius.block,
        overflow: 'hidden',
        // A fresh connection starts from the red it replaces.
        backgroundColor: isFine && !isFresh ? fine.tone : attention.tone,
        paddingHorizontal: 20,
        paddingTop: 20,
        paddingBottom: 22,
      }}
    >
      {isFine &&
        isFresh &&
        (isMotionReduced ? (
          <Fade color={fine.tone} />
        ) : (
          <Pour
            color={fine.tone}
            isEntering
            origin={(width, height) => [width * 0.8, height * 0.78]}
          />
        ))}
      {isMoving && (
        <View
          testID="sparks"
          pointerEvents="none"
          accessibilityElementsHidden
          importantForAccessibility="no-hide-descendants"
          style={{ position: 'absolute', left: 46, top: 46 }}
        >
          {burst.map(([x, y, color], i) => (
            <Drop key={`${x} ${y}`} x={x} y={y} color={color} delay={i * 20} />
          ))}
        </View>
      )}
      <InkContext.Provider value={ink}>
        <AreaBlockContext.Provider value={true}>
          <View style={{ flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: 14 }}>
            <Animated.View
              style={
                isMoving && {
                  transform: [
                    {
                      translateY: fall.interpolate({ inputRange: [0, 1], outputRange: [-64, 0] }),
                    },
                  ],
                }
              }
            >
              <ServiceDrop
                mark={mark}
                color="orgeat"
                size="md"
                {...(provider !== undefined && { provider })}
              />
            </Animated.View>
            <View style={{ flexGrow: 1, flexShrink: 1 }}>
              <Text accessibilityRole="header" style={[poster(42), { color: ink }]}>
                {name}
              </Text>
              <Text style={[text.body, { fontWeight: '600', color: ink }]}>{account}</Text>
            </View>
            <StatusBadge kind="ink" icon={status.icon} label={status.label} />
          </View>
          <Animated.View
            style={
              isMoving && {
                transform: [
                  { translateY: rise.interpolate({ inputRange: [0, 1], outputRange: [60, 0] }) },
                ],
              }
            }
          >
            <Text
              accessibilityLiveRegion={isFresh ? 'polite' : 'none'}
              style={[text.body, { marginTop: 14, fontWeight: '600', color: ink }]}
            >
              {message}
            </Text>
          </Animated.View>
          {action !== undefined && <View style={{ marginTop: 16 }}>{action}</View>}
        </AreaBlockContext.Provider>
      </InkContext.Provider>
    </View>
  );
}

/** A linked service that deserves a block of its own: it needs a new sign-in, or just got one. */
export function ServiceCard(props: ServiceCardProps) {
  const { colors } = useTheme();
  const { error } = props;
  useEffect(() => {
    if (error !== undefined && Platform.OS === 'ios') {
      AccessibilityInfo.announceForAccessibility(error);
    }
  }, [error]);
  return (
    <View style={{ gap: 10 }}>
      {/* The entrance plays again when the state changes, and only then. */}
      <Card key={props.state} {...props} />
      {props.error !== undefined && (
        <View
          accessible
          accessibilityRole="alert"
          accessibilityLiveRegion="assertive"
          style={{ flexDirection: 'row', gap: 8, paddingHorizontal: 8 }}
        >
          <Icon icon={CircleAlert} size="sm" color={colors.danger} />
          <Text style={[text.label, { flex: 1, color: colors.ink }]}>{props.error}</Text>
        </View>
      )}
    </View>
  );
}
