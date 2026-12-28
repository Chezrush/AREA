import { useTheme } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import type { ReactNode } from 'react';
import { KeyboardAvoidingView, Platform, RefreshControl, ScrollView, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

/** Props of {@link Screen}. */
export interface ScreenProps {
  children: ReactNode;
  /** Stays above what scrolls, such as an action that failed: it is seen from anywhere in a list. */
  banner?: ReactNode;
  /** Pull to refresh, for a screen that shows data of the server. */
  refresh?: { isRefreshing: boolean; onRefresh: () => void };
  /** The navigator draws the header of this screen, and leaves the room of the system bar. */
  hasHeader?: boolean;
}

/** The scrolling ground of a screen, with its margins. */
export function Screen({ children, banner, refresh, hasHeader = false }: ScreenProps) {
  const { colors } = useTheme();
  const insets = useSafeAreaInsets();
  const top = (hasHeader ? 0 : insets.top) + space['3'];
  const sides = {
    paddingLeft: insets.left + space['4'],
    paddingRight: insets.right + space['4'],
  };

  return (
    // iOS moves the field by itself; Android needs the room of the keyboard taken from the screen.
    <KeyboardAvoidingView
      behavior="padding"
      enabled={Platform.OS === 'android'}
      style={{ flex: 1, backgroundColor: colors.ground }}
    >
      {banner ? <View style={{ paddingTop: top, ...sides }}>{banner}</View> : null}
      <ScrollView
        testID="screen"
        contentContainerStyle={{
          flexGrow: 1,
          gap: space['4'],
          paddingTop: banner ? space['3'] : top,
          paddingBottom: insets.bottom + space['5'],
          ...sides,
        }}
        automaticallyAdjustKeyboardInsets
        keyboardShouldPersistTaps="handled"
        {...(refresh && {
          refreshControl: (
            <RefreshControl
              refreshing={refresh.isRefreshing}
              onRefresh={refresh.onRefresh}
              progressViewOffset={top}
              tintColor={colors.ink}
              colors={[colors.ink]}
              progressBackgroundColor={colors.s1}
            />
          ),
        })}
      >
        {children}
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
