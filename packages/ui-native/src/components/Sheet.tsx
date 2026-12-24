import type { ReactNode } from 'react';
import { Platform, Pressable, ScrollView, Text, useWindowDimensions, View } from 'react-native';
import { poster, touchTarget, useTheme } from '../theme';
import { Overlay } from './Overlay';

const isAndroid = Platform.OS === 'android';

/** Props of {@link Sheet}. */
export interface SheetProps {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  title: string;
  /** Names the handle, which closes the sheet. */
  closeLabel: string;
  children: ReactNode;
  size?: 'auto' | 'full';
  /** Shown in place of the title, which then only names the sheet. */
  header?: ReactNode;
  /** Above the title, such as the preview of a notification. */
  preview?: ReactNode;
}

/** A panel that comes from the bottom. */
export function Sheet({
  isOpen,
  onOpenChange,
  title,
  closeLabel,
  children,
  size = 'auto',
  header,
  preview,
}: SheetProps) {
  const { colors } = useTheme();
  const { height } = useWindowDimensions();
  const close = () => onOpenChange(false);
  const corner = isAndroid ? 28 : 40;
  return (
    <Overlay isOpen={isOpen} onDismiss={close} placement="bottom" announcement={title}>
      <View
        role="dialog"
        accessibilityLabel={title}
        style={{
          // The screen behind stays visible above a sheet that fits its content.
          flexShrink: 1,
          maxHeight: height - 64,
          ...(size === 'full' && { height: height - 64 }),
          borderTopLeftRadius: corner,
          borderTopRightRadius: corner,
          backgroundColor: colors.s1,
        }}
      >
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={closeLabel}
          onPress={close}
          style={{
            alignSelf: 'center',
            minWidth: 80,
            minHeight: Math.max(48, touchTarget),
            // Over the content that starts under its lower half, so that all of it can be pressed.
            zIndex: 1,
            alignItems: 'center',
            paddingTop: isAndroid ? 22 : 8,
          }}
        >
          <View
            style={{
              width: isAndroid ? 32 : 40,
              height: isAndroid ? 4 : 5,
              borderRadius: 5,
              backgroundColor: isAndroid ? colors.ink2 : colors.edge,
            }}
          />
        </Pressable>
        <ScrollView
          keyboardShouldPersistTaps="handled"
          style={{ flexGrow: 0, marginTop: isAndroid ? -10 : -20 }}
          contentContainerStyle={{ paddingHorizontal: 20, paddingBottom: 44, gap: 14 }}
        >
          {preview}
          {header ?? (
            <Text
              accessibilityRole="header"
              // A question asked under a preview is set larger than the name of a panel.
              style={[poster(preview === undefined ? 36 : 54), { color: colors.ink }]}
            >
              {title}
            </Text>
          )}
          {children}
        </ScrollView>
      </View>
    </Overlay>
  );
}
