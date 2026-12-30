import { Check, type LucideIcon } from 'lucide-react-native';
import {
  type ComponentRef,
  cloneElement,
  type ReactElement,
  useEffect,
  useRef,
  useState,
} from 'react';
import {
  Animated,
  Modal,
  Platform,
  Pressable,
  ScrollView,
  Text,
  useWindowDimensions,
  View,
} from 'react-native';
import { useTheme } from '../theme';
import { Icon } from './Icon';
import { nativeDriver } from './motion';

const isAndroid = Platform.OS === 'android';
const width = 250;
const rowHeight = 48;

/** One command of a {@link Menu}. */
export interface MenuAction {
  id: string;
  label: string;
  icon?: LucideIcon;
  isDanger?: boolean;
  isDisabled?: boolean;
  /** The current choice, when the menu chooses a setting. */
  isSelected?: boolean;
}

/** Props of {@link Menu}. */
export interface MenuProps {
  /** A Button or a pressable row. It names the menu. */
  trigger: ReactElement<{ onPress?: () => void }>;
  items: readonly MenuAction[];
  onAction: (id: string) => void;
  /** Starts open, as soon as the trigger has its place. */
  defaultOpen?: boolean;
}

/** Commands behind one control, shown next to it. */
export function Menu({ trigger, items, onAction, defaultOpen = false }: MenuProps) {
  const { colors, scheme, isMotionReduced } = useTheme();
  // In the dark theme, the menu is lighter than the rows it covers.
  const isDark = scheme === 'dark';
  const surface = isDark ? colors.s2 : colors.glassOpaque;
  const window = useWindowDimensions();
  const anchor = useRef<ComponentRef<typeof View>>(null);
  const [isOpen, setOpen] = useState(false);
  // Kept when the menu closes: iOS still draws it for a moment, and without a place it would show in
  // the top left corner.
  const [place, setPlace] = useState({ top: 0, right: 0 });
  const [isAbove, setAbove] = useState(false);
  const [progress] = useState(() => new Animated.Value(0));
  useEffect(() => {
    progress.setValue(isOpen && isMotionReduced ? 1 : 0);
    if (!isOpen || isMotionReduced) return;
    const enter = Animated.timing(progress, {
      toValue: 1,
      duration: 160,
      useNativeDriver: nativeDriver,
    });
    enter.start();
    return () => enter.stop();
  }, [isOpen, isMotionReduced, progress]);
  const close = () => setOpen(false);
  const open = () => {
    // A menu longer than the screen scrolls.
    const height = Math.min(items.length * rowHeight + 16, window.height - 16);
    setOpen(true);
    setPlace({ top: window.height / 2 - height / 2, right: 16 });
    anchor.current?.measureInWindow((x, y, w, h) => {
      const below = y + h + 4;
      // Above the control when there is no room under it.
      const hasNoRoom = below + height > window.height;
      setAbove(hasNoRoom);
      setPlace({
        top: hasNoRoom ? Math.max(8, y - height - 4) : below,
        right: Math.min(Math.max(8, window.width - x - w), window.width - width - 8),
      });
    });
  };
  // The place of the menu is the one of its trigger: known once laid out.
  const isWaiting = useRef(defaultOpen);
  const openOnce = () => {
    if (!isWaiting.current) return;
    isWaiting.current = false;
    open();
  };
  const hasSelection = items.some((item) => item.isSelected !== undefined);
  return (
    <View testID="menu-anchor" ref={anchor} collapsable={false} onLayout={openOnce}>
      {cloneElement(trigger, { onPress: open })}
      <Modal visible={isOpen} transparent animationType="none" onRequestClose={close}>
        <Animated.View
          pointerEvents="none"
          style={{
            position: 'absolute',
            top: 0,
            right: 0,
            bottom: 0,
            left: 0,
            backgroundColor: colors.scrim,
            opacity: progress.interpolate({ inputRange: [0, 1], outputRange: [0, 0.6] }),
          }}
        />
        <Pressable
          testID="scrim"
          accessible={false}
          importantForAccessibility="no"
          onPress={close}
          style={{ position: 'absolute', top: 0, right: 0, bottom: 0, left: 0 }}
        />
        <Animated.View
          testID="menu"
          role="menu"
          accessibilityViewIsModal
          onAccessibilityEscape={close}
          style={{
            position: 'absolute',
            ...place,
            width,
            maxHeight: window.height - 16,
            overflow: 'hidden',
            paddingVertical: isAndroid ? 8 : 0,
            borderRadius: isAndroid ? 12 : 24,
            backgroundColor: surface,
            borderWidth: 1,
            borderColor: colors.glassEdge,
            boxShadow: colors.shadowFloat,
            opacity: progress,
            // It grows from the control it belongs to.
            transformOrigin: isAbove ? 'bottom right' : 'top right',
            transform: [
              { scale: progress.interpolate({ inputRange: [0, 1], outputRange: [0.9, 1] }) },
            ],
          }}
        >
          <ScrollView bounces={false}>
            {items.map((item, index) => {
              const ink = item.isDanger ? colors.danger : colors.ink;
              const check = hasSelection && (
                <View style={{ width: 16 }}>
                  {item.isSelected && <Icon icon={Check} size="sm" color={ink} />}
                </View>
              );
              const glyph = item.icon && <Icon icon={item.icon} size="sm" color={ink} />;
              return (
                <Pressable
                  key={item.id}
                  accessibilityRole="menuitem"
                  accessibilityLabel={item.label}
                  accessibilityState={{
                    disabled: item.isDisabled ?? false,
                    ...(hasSelection && { selected: item.isSelected ?? false }),
                  }}
                  disabled={item.isDisabled ?? false}
                  onPress={() => {
                    close();
                    onAction(item.id);
                  }}
                  style={({ pressed }) => ({
                    flexDirection: 'row',
                    alignItems: 'center',
                    gap: 12,
                    minHeight: rowHeight,
                    paddingHorizontal: 16,
                    opacity: item.isDisabled ? 0.55 : 1,
                    borderTopWidth: !isAndroid && index > 0 ? 1 : 0,
                    borderTopColor: isDark ? colors.glassEdge : colors.line,
                    backgroundColor: pressed ? (isDark ? colors.s1 : colors.s2) : 'transparent',
                  })}
                >
                  {/* iOS marks the choice at the start and draws the icon at the end. */}
                  {isAndroid ? glyph : check}
                  <Text style={{ flex: 1, fontSize: 17, fontWeight: '500', color: ink }}>
                    {item.label}
                  </Text>
                  {isAndroid ? check : glyph}
                </Pressable>
              );
            })}
          </ScrollView>
        </Animated.View>
      </Modal>
    </View>
  );
}
