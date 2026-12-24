import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { BatteryFull, History, Layers, Signal, Store, User, Wifi } from 'lucide-react-native';
import { useCallback, useState } from 'react';
import { ScrollView, Text, View } from 'react-native';
import { ContainedOverlays } from '../components/Overlay';
import { TabBar } from '../components/TabBar';
import { TwoPane } from '../components/TwoPane';
import { useTheme } from '../theme';
import {
  openStory,
  type PhonePlatform,
  PlatformProvider,
  screenParameters,
  useCopy,
} from './frame';
import { Detail, HomeList } from './sample';

const copy = {
  fr: { nav: 'Navigation principale', home: 'Mes AREA', history: 'Historique', profile: 'Profil' },
  en: { nav: 'Main navigation', home: 'My AREAs', history: 'History', profile: 'Profile' },
};

export const sizes = {
  se: { platform: 'ios', width: 375, height: 667, top: 36, title: 'lg' },
  compact: { platform: 'android', width: 360, height: 780, top: 50, title: 'lg' },
  proMax: { platform: 'ios', width: 440, height: 956, top: 66, title: 'lg' },
  foldable: { platform: 'android', width: 673, height: 841, top: 50, title: 'lg' },
  tablet: { platform: 'ios', width: 1194, height: 834, top: 40, title: 'lg' },
} as const satisfies Record<
  string,
  { platform: PhonePlatform; width: number; height: number; top: number; title: 'md' | 'lg' | 'xl' }
>;

/** The home of the application on a screen of a given size, with the detail beside it if wide. */
export function SizeScreen({ size }: { size: keyof typeof sizes }) {
  const { width, height, top, title } = sizes[size];
  const words = useCopy(copy);
  const platform = sizes[size].platform;
  // Outside a PhoneFrame: the platform is given by hand.
  const go = useCallback(
    (screen: string) => openStory(`mobile-screens-${screen}--${platform}`),
    [platform],
  );
  const { colors } = useTheme();
  const [isOpen, setOpen] = useState(false);
  const list = (
    <ScrollView
      style={{ flex: 1 }}
      showsVerticalScrollIndicator={false}
      contentContainerStyle={{ paddingTop: top, paddingHorizontal: 16, paddingBottom: 132 }}
    >
      <HomeList titleSize={title} onOpen={() => setOpen(true)} />
    </ScrollView>
  );
  const detail = (
    <Detail topInset={top} onBack={() => setOpen(false)} onFollow={() => go('live')} />
  );
  return (
    <PlatformProvider value={platform}>
      <ContainedOverlays>
        <View
          testID={`size-${size}`}
          style={{
            width,
            height,
            overflow: 'hidden',
            borderRadius: size === 'se' ? 20 : 34,
            borderWidth: 1,
            borderColor: colors.line,
            backgroundColor: colors.ground,
          }}
        >
          <TwoPane list={list} detail={detail} isDetailShown={isOpen} />
          {/* The signs of the system, over the screen. */}
          <View
            pointerEvents="none"
            accessibilityElementsHidden
            importantForAccessibility="no-hide-descendants"
            style={{
              position: 'absolute',
              top: size === 'se' ? 6 : 14,
              left: 26,
              right: 26,
              flexDirection: 'row',
              justifyContent: 'space-between',
            }}
          >
            <Text style={{ color: colors.ink, fontSize: 15, fontWeight: '600' }}>9:41</Text>
            <View style={{ flexDirection: 'row', gap: 6 }}>
              <Signal size={15} color={colors.ink} />
              <Wifi size={15} color={colors.ink} />
              <BatteryFull size={20} color={colors.ink} />
            </View>
          </View>
          <View style={{ position: 'absolute', left: 0, right: 0, bottom: 0 }}>
            {(!isOpen || size === 'tablet') && (
              <View style={size === 'tablet' && { width: 360 }}>
                <TabBar
                  label={words.nav}
                  selected="home"
                  onChange={(id) => {
                    if (id !== 'home') go(id);
                  }}
                  items={[
                    { id: 'home', label: words.home, icon: Layers },
                    { id: 'history', label: words.history, icon: History },
                    { id: 'store', label: 'Store', icon: Store },
                    { id: 'profile', label: words.profile, icon: User },
                  ]}
                />
              </View>
            )}
          </View>
        </View>
      </ContainedOverlays>
    </PlatformProvider>
  );
}

const meta = {
  title: 'Mobile/Screens/Sizes',
  parameters: screenParameters,
  excludeStories: /Screen$|^sizes$/,
} satisfies Meta;

export default meta;

export const SeIos: StoryObj = { render: () => <SizeScreen size="se" /> };
export const CompactAndroid: StoryObj = { render: () => <SizeScreen size="compact" /> };
export const ProMaxIos: StoryObj = { render: () => <SizeScreen size="proMax" /> };
export const FoldableAndroid: StoryObj = { render: () => <SizeScreen size="foldable" /> };
export const TabletIos: StoryObj = { render: () => <SizeScreen size="tablet" /> };
