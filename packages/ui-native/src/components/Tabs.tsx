import { radius } from '@area/ui-tokens';
import { type ReactNode, useState } from 'react';
import { Animated, Platform, Pressable, ScrollView, Text, View } from 'react-native';
import { text, useTheme } from '../theme';
import { Count } from './Count';
import { usePress } from './press';

/** One tab of {@link Tabs}. */
export interface TabItem {
  id: string;
  label: string;
  count?: number;
  /** Shown under the row when the tab is selected. Without it, the screen reacts to `onChange`. */
  content?: ReactNode;
}

/** Props of {@link Tabs}. */
export interface TabsProps {
  /** Names the row of tabs. */
  label: string;
  items: readonly TabItem[];
  selected?: string;
  defaultSelected?: string;
  onChange?: (id: string) => void;
  /** `ink` filters what is listed, `accent` switches between parts of a screen. */
  variant?: 'ink' | 'accent';
}

function Tab({
  item,
  isSelected,
  variant,
  onPress,
}: {
  item: TabItem;
  isSelected: boolean;
  variant: 'ink' | 'accent';
  onPress: () => void;
}) {
  const { colors } = useTheme();
  const press = usePress();
  const filled =
    variant === 'ink'
      ? { ground: colors.ink, ink: colors.ground }
      : { ground: colors.accent, ink: colors.onAccent };
  const ink = isSelected ? filled.ink : colors.ink;
  return (
    <Animated.View style={press.style}>
      <Pressable
        accessibilityRole="tab"
        accessibilityLabel={item.count === undefined ? item.label : `${item.label}, ${item.count}`}
        accessibilityState={{ selected: isSelected }}
        onPress={onPress}
        onPressIn={press.onPressIn}
        onPressOut={press.onPressOut}
        style={{
          flexDirection: 'row',
          alignItems: 'center',
          gap: 8,
          minHeight: Platform.OS === 'android' ? 48 : 44,
          paddingHorizontal: 18,
          borderRadius: radius.full,
          backgroundColor: isSelected ? filled.ground : 'transparent',
        }}
      >
        <Text style={[text.label, { fontWeight: '600', color: ink }]}>{item.label}</Text>
        {item.count !== undefined && <Count value={item.count} />}
      </Pressable>
    </Animated.View>
  );
}

/** Views of one subject, one at a time. */
export function Tabs({
  label,
  items,
  selected,
  defaultSelected,
  onChange,
  variant = 'ink',
}: TabsProps) {
  const [own, setOwn] = useState(defaultSelected ?? items[0]?.id);
  const current = selected ?? own;
  const content = items.find((item) => item.id === current)?.content;
  return (
    <View style={{ gap: 16 }}>
      <ScrollView
        horizontal
        showsHorizontalScrollIndicator={false}
        accessibilityRole="tablist"
        accessibilityLabel={label}
        style={{ flexGrow: 0 }}
        contentContainerStyle={{ gap: 6 }}
      >
        {items.map((item) => (
          <Tab
            key={item.id}
            item={item}
            isSelected={item.id === current}
            variant={variant}
            onPress={() => {
              if (item.id === current) return;
              setOwn(item.id);
              onChange?.(item.id);
            }}
          />
        ))}
      </ScrollView>
      {content}
    </View>
  );
}
