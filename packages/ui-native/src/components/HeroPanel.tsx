import type { ReactElement, ReactNode } from 'react';
import { type RefreshControlProps, ScrollView, View } from 'react-native';
import { type Tone, useTheme, useTone } from '../theme';
import { InkContext } from './ink';

/** Props of {@link HeroPanel}. */
export interface HeroPanelProps {
  color: Exclude<Tone, 'off'>;
  /** On the colour: the AppBar, the title, the chain. */
  header: ReactNode;
  /** On the ground, in the rounded panel that rises over the colour. */
  children: ReactNode;
  /** Room of the system bars. */
  topInset?: number;
  bottomInset?: number;
  /** Pull to refresh the panel. */
  refreshControl?: ReactElement<RefreshControlProps>;
}

/** A screen about one thing: its colour on top, what can be done with it below. */
export function HeroPanel({
  color,
  header,
  children,
  topInset = 62,
  bottomInset = 40,
  refreshControl,
}: HeroPanelProps) {
  const { colors } = useTheme();
  const { tone, ink } = useTone(color);
  return (
    <View style={{ flex: 1, backgroundColor: tone }}>
      <View style={{ paddingTop: topInset, paddingHorizontal: 20, paddingBottom: 24, gap: 14 }}>
        <InkContext.Provider value={ink}>{header}</InkContext.Provider>
      </View>
      <ScrollView
        // A field of the panel stays above the keyboard, and a button takes its first press.
        automaticallyAdjustKeyboardInsets
        keyboardShouldPersistTaps="handled"
        {...(refreshControl && { refreshControl })}
        style={{
          flexGrow: 1,
          borderTopLeftRadius: 42,
          borderTopRightRadius: 42,
          backgroundColor: colors.ground,
        }}
        contentContainerStyle={{
          flexGrow: 1,
          paddingTop: 24,
          paddingHorizontal: 20,
          paddingBottom: bottomInset,
          gap: 16,
        }}
      >
        {children}
      </ScrollView>
    </View>
  );
}
