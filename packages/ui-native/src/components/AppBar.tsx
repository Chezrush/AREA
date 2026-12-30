import { palette, radius } from '@area/ui-tokens';
import { ArrowLeft, ChevronLeft, X } from 'lucide-react-native';
import { type ReactNode, useContext } from 'react';
import { Animated, Platform, Pressable, View } from 'react-native';
import { useTheme } from '../theme';
import { Icon } from './Icon';
import { InkContext } from './ink';
import { usePress } from './press';

/** Props of {@link AppBar}. */
export type AppBarProps = {
  /** In the middle, such as the state of what the screen shows. */
  center?: ReactNode;
  /** At the end, such as a Switch. */
  trailing?: ReactNode;
  /** The ink of the bare arrow of Android. By default the one of the colour behind the bar. */
  color?: string;
} & (
  | {
      onBack: () => void;
      /** Names the back button, with where it leads. */
      backLabel: string;
      /** `close` leaves a flow, `back` goes up. */
      backIcon?: 'back' | 'close';
    }
  | { onBack?: never; backLabel?: never; backIcon?: never }
);

/** The top of a screen reached from another: a way back and, at most, one state and one control. */
export function AppBar({
  onBack,
  backLabel,
  backIcon = 'back',
  center,
  trailing,
  color,
}: AppBarProps) {
  const { colors } = useTheme();
  const ink = useContext(InkContext);
  const press = usePress();
  const isAndroid = Platform.OS === 'android';
  const arrow = isAndroid ? ArrowLeft : ChevronLeft;
  return (
    <View
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'space-between',
        gap: 8,
        minHeight: 48,
      }}
    >
      {/* The sides have the same room, so that the middle stays in the middle. */}
      <View style={{ flexGrow: 1, flexBasis: 0, alignItems: 'flex-start' }}>
        {onBack && (
          <Animated.View style={press.style}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={backLabel}
              onPress={onBack}
              onPressIn={press.onPressIn}
              onPressOut={press.onPressOut}
              style={{
                width: 48,
                height: 48,
                borderRadius: radius.full,
                alignItems: 'center',
                justifyContent: 'center',
                // iOS puts the arrow in a dark drop, Android draws it bare.
                backgroundColor: isAndroid ? 'transparent' : palette.cassis,
              }}
            >
              <Icon
                icon={backIcon === 'close' ? X : arrow}
                size="lg"
                color={isAndroid ? (color ?? ink ?? colors.ink) : palette.orgeat}
              />
            </Pressable>
          </Animated.View>
        )}
      </View>
      {/* A badge places itself at the top of what holds it: each slot is centred as a whole. */}
      {center !== undefined && <View>{center}</View>}
      <View style={{ flexGrow: 1, flexBasis: 0, alignItems: 'flex-end' }}>
        <View>{trailing}</View>
      </View>
    </View>
  );
}
