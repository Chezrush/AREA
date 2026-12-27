import { useTheme } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import type { ReactNode } from 'react';
import { RefreshControl, ScrollView, View } from 'react-native';

/** Props of {@link Screen}. */
export interface ScreenProps {
  children: ReactNode;
  /** Stays above what scrolls, such as an action that failed: it is seen from anywhere in a list. */
  banner?: ReactNode;
  /** Pull to refresh, for a screen that shows data of the server. */
  refresh?: { isRefreshing: boolean; onRefresh: () => void };
}

/** The scrolling ground of a screen, with its margins. */
export function Screen({ children, banner, refresh }: ScreenProps) {
  const { colors } = useTheme();

  return (
    <View style={{ flex: 1, backgroundColor: colors.ground }}>
      {banner ? <View style={{ padding: space['4'], paddingBottom: 0 }}>{banner}</View> : null}
      <ScrollView
        contentContainerStyle={{ flexGrow: 1, gap: space['4'], padding: space['4'] }}
        keyboardShouldPersistTaps="handled"
        {...(refresh && {
          refreshControl: (
            <RefreshControl
              refreshing={refresh.isRefreshing}
              onRefresh={refresh.onRefresh}
              tintColor={colors.ink}
              colors={[colors.ink]}
              progressBackgroundColor={colors.s1}
            />
          ),
        })}
      >
        {children}
      </ScrollView>
    </View>
  );
}
