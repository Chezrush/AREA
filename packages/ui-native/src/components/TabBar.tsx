import { radius } from '@area/ui-tokens';
import type { LucideIcon } from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { Animated, Platform, Pressable, Text, useWindowDimensions, View } from 'react-native';
import { useTheme } from '../theme';
import { Count } from './Count';
import { Icon } from './Icon';
import { nativeDriver } from './motion';

const isAndroid = Platform.OS === 'android';
/** Width of a destination of the floating dock. */
const slot = 81;
const inset = 6;

/** One destination of the {@link TabBar}. */
export interface TabBarItem {
  id: string;
  label: string;
  icon: LucideIcon;
  /** What waits there. */
  count?: number;
}

/** Props of {@link TabBar}. */
export interface TabBarProps {
  /** Names the navigation. */
  label: string;
  items: readonly TabBarItem[];
  selected: string;
  onChange: (id: string) => void;
  /** Room kept under the bar for the gesture area of the system. */
  bottomInset?: number;
}

function Destination({
  item,
  isSelected,
  onPress,
  width,
}: {
  item: TabBarItem;
  isSelected: boolean;
  onPress: () => void;
  width?: number;
}) {
  const { colors } = useTheme();
  // On the dock the accent slides behind the whole destination; on Android it marks the icon.
  const isOnAccent = isSelected && !isAndroid;
  const ink = isOnAccent ? colors.onAccent : isAndroid && !isSelected ? colors.ink2 : colors.ink;
  return (
    <Pressable
      accessibilityRole="tab"
      accessibilityLabel={item.count === undefined ? item.label : `${item.label}, ${item.count}`}
      accessibilityState={{ selected: isSelected }}
      onPress={onPress}
      style={[
        { alignItems: 'center', justifyContent: 'center' },
        isAndroid ? { flex: 1, minHeight: 64, gap: 4 } : { width, height: 56, gap: 3 },
      ]}
    >
      <View
        style={
          isAndroid && {
            width: 64,
            height: 32,
            borderRadius: radius.full,
            alignItems: 'center',
            justifyContent: 'center',
            backgroundColor: isSelected ? colors.accent : 'transparent',
          }
        }
      >
        <Icon
          icon={item.icon}
          size={isAndroid ? 'lg' : 'md'}
          color={isAndroid && isSelected ? colors.onAccent : ink}
        />
      </View>
      <Text
        numberOfLines={1}
        maxFontSizeMultiplier={1.4}
        style={{
          fontSize: isAndroid ? 12 : 11,
          fontWeight: isAndroid ? (isSelected ? '700' : '500') : '600',
          color: ink,
        }}
      >
        {item.label}
      </Text>
      {item.count !== undefined && (
        <View style={{ position: 'absolute', top: 2, left: '55%' }}>
          <Count value={item.count} />
        </View>
      )}
    </Pressable>
  );
}

/** The destinations of the application: a floating dock on iOS, a navigation bar on Android. */
export function TabBar({ label, items, selected, onChange, bottomInset = 24 }: TabBarProps) {
  const { colors, isMotionReduced } = useTheme();
  const window = useWindowDimensions();
  const index = Math.max(
    0,
    items.findIndex((item) => item.id === selected),
  );
  const [position] = useState(() => new Animated.Value(index));
  useEffect(() => {
    if (isMotionReduced) {
      position.setValue(index);
      return;
    }
    const slide = Animated.spring(position, {
      toValue: index,
      speed: 14,
      bounciness: 9,
      useNativeDriver: nativeDriver,
    });
    slide.start();
    return () => slide.stop();
  }, [index, isMotionReduced, position]);
  // Five destinations still fit a narrow phone.
  const width = Math.min(slot, (window.width - 24 - inset * 2) / items.length);
  const destinations = items.map((item) => (
    <Destination
      key={item.id}
      item={item}
      isSelected={item.id === selected}
      width={width}
      onPress={() => onChange(item.id)}
    />
  ));
  if (isAndroid) {
    return (
      <View
        accessibilityRole="tablist"
        accessibilityLabel={label}
        style={{
          flexDirection: 'row',
          paddingVertical: 8,
          paddingBottom: 8 + bottomInset,
          backgroundColor: colors.s1,
        }}
      >
        {destinations}
      </View>
    );
  }
  return (
    <View
      accessibilityRole="tablist"
      accessibilityLabel={label}
      style={{
        alignSelf: 'center',
        flexDirection: 'row',
        padding: inset,
        marginBottom: bottomInset,
        borderRadius: radius.full,
        backgroundColor: colors.glassBg,
        borderWidth: 1,
        borderColor: colors.glassEdge,
        boxShadow: colors.shadowFloat,
      }}
    >
      <Animated.View
        style={{
          position: 'absolute',
          top: inset,
          bottom: inset,
          left: inset,
          width,
          borderRadius: radius.full,
          backgroundColor: colors.accent,
          transform: [{ translateX: Animated.multiply(position, width) }],
        }}
      />
      {destinations}
    </View>
  );
}
