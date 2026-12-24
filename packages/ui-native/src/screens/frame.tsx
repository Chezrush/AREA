/**
 * The phone around the screens of the application, for the stories only.
 *
 * Conventions for a screen story file:
 * - `title: 'Mobile/Screens/<Name>'` and `parameters: screenParameters`;
 * - export names end in `Ios` or `Android` (`Ios`, `Android`, `EmptyIos`, `EnglishAndroid`):
 *   a story id ending in `android` renders the Android look of the components;
 * - `useGo()('<name>', '<state>')` opens `mobile-screens-<name>--<state>-<platform>`.
 * The tab bar opens the screens `home`, `history`, `store` and `profile`.
 * A Dialog, Sheet or ActionSheet stays inside the phone: render it at the root of the screen (or
 * in `overlay`), never inside a List or a scroll, or it takes the size of that view.
 */
import { BatteryFull, History, Layers, Signal, Store, User, Wifi } from 'lucide-react-native';
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
  useSyncExternalStore,
} from 'react';
import { ScrollView, type StyleProp, Text, View, type ViewStyle } from 'react-native';
import { ContainedOverlays } from '../components/Overlay';
import { TabBar } from '../components/TabBar';
import { ThemeProvider, useTheme } from '../theme';

export type PhonePlatform = 'ios' | 'android';
export type Lang = 'fr' | 'en';
export type TabId = 'home' | 'history' | 'store' | 'profile';
export type SchemeChoice = 'system' | 'light' | 'dark';

/** Parameters of every screen story. */
export const screenParameters = { screen: true, layout: 'padded' } as const;

/** Size and bars of each phone of the boards. */
export const phones = {
  ios: { width: 393, height: 852, top: 62, radius: 52 },
  android: { width: 412, height: 915, top: 50, radius: 34 },
} as const;

/** A setting that lives as long as the preview, shared by the screens one navigates through. */
function createSetting<T extends string>(initial: T) {
  let value = initial;
  const listeners = new Set<() => void>();
  return {
    get: () => value,
    set: (next: T) => {
      value = next;
      for (const listener of listeners) listener();
    },
    subscribe: (listener: () => void) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
  };
}

const language = createSetting<Lang>('fr');
const scheme = createSetting<SchemeChoice>('system');
/** True from a press that leaves a screen until the next screen shows. */
let isNavigating = false;

/** The language of the screens, and the way to change it. */
export function useLang() {
  const lang = useSyncExternalStore(language.subscribe, language.get, language.get);
  return [lang, language.set] as const;
}

/** The texts of a screen in the current language. */
export function useCopy<C extends Record<Lang, unknown>>(copy: C): C[Lang] {
  return copy[useLang()[0]];
}

/** The theme chosen in the settings of the application. */
export function useSchemeChoice() {
  const choice = useSyncExternalStore(scheme.subscribe, scheme.get, scheme.get);
  return [choice, scheme.set] as const;
}

const PlatformContext = createContext<PhonePlatform>('ios');

export const usePlatform = () => useContext(PlatformContext);

/** For a screen drawn outside {@link PhoneFrame}. */
export const PlatformProvider = PlatformContext.Provider;

/** setTimeout that is cancelled when the screen goes away. */
export function useLater() {
  const timers = useRef<ReturnType<typeof setTimeout>[]>([]);
  useEffect(() => () => timers.current.forEach(clearTimeout), []);
  return useCallback((run: () => void, delay: number) => {
    timers.current.push(setTimeout(run, delay));
  }, []);
}

interface Channel {
  emit: (event: string, payload: object) => void;
}

/** Opens another screen of the preview. Does nothing outside Storybook, such as in a test. */
export function openStory(storyId: string) {
  isNavigating = true;
  const { __STORYBOOK_ADDONS_CHANNEL__: channel } = globalThis as {
    __STORYBOOK_ADDONS_CHANNEL__?: Channel;
  };
  // The manager follows `selectStory`; the bare preview only knows `setCurrentStory`.
  const event = globalThis.parent === globalThis.self ? 'setCurrentStory' : 'selectStory';
  channel?.emit(event, { storyId, viewMode: 'story' });
}

/** `go('history')`, or `go('home', 'empty')` for a state, on the platform of the current phone. */
export function useGo() {
  const platform = usePlatform();
  return useCallback(
    (screen: string, state?: string) =>
      openStory(`mobile-screens-${screen}--${state ? `${state}-` : ''}${platform}`),
    [platform],
  );
}

const tabWords = {
  fr: { nav: 'Navigation principale', home: 'Mes AREA', history: 'Historique', profile: 'Profil' },
  en: { nav: 'Main navigation', home: 'My AREAs', history: 'History', profile: 'Profile' },
};

function Tabs({ selected }: { selected: TabId }) {
  const words = useCopy(tabWords);
  const go = useGo();
  return (
    <View style={{ position: 'absolute', left: 0, right: 0, bottom: 0, zIndex: 20 }}>
      <TabBar
        label={words.nav}
        selected={selected}
        onChange={(id) => go(id)}
        items={[
          { id: 'home', label: words.home, icon: Layers },
          { id: 'history', label: words.history, icon: History },
          { id: 'store', label: 'Store', icon: Store },
          { id: 'profile', label: words.profile, icon: User },
        ]}
      />
    </View>
  );
}

function StatusBar({ platform, color }: { platform: PhonePlatform; color: string }) {
  const isIos = platform === 'ios';
  return (
    <View
      pointerEvents="none"
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      style={{
        position: 'absolute',
        top: 0,
        left: 0,
        right: 0,
        zIndex: 30,
        height: isIos ? 54 : 40,
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'space-between',
        paddingLeft: isIos ? 52 : 26,
        paddingRight: isIos ? 26 : 22,
      }}
    >
      <Text style={{ color, fontSize: isIos ? 17 : 14, fontWeight: isIos ? '600' : '500' }}>
        9:41
      </Text>
      <View
        style={{
          position: 'absolute',
          left: '50%',
          top: isIos ? 11 : 13,
          width: isIos ? 125 : 14,
          height: isIos ? 37 : 14,
          marginLeft: isIos ? -62.5 : -7,
          borderRadius: 99,
          backgroundColor: '#000000',
        }}
      />
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
        <Signal size={15} color={color} />
        <Wifi size={15} color={color} />
        <BatteryFull size={20} color={color} />
      </View>
    </View>
  );
}

/** Props of {@link PhoneFrame}. */
export interface PhoneFrameProps {
  platform: PhonePlatform;
  /** The destination of the tab bar. Without it the screen has no tab bar. */
  tab?: TabId;
  /** The language the story starts in. A press that navigates keeps the current one. */
  lang?: Lang;
  /** Writing of the system bars, on a coloured header. */
  barColor?: string;
  /** Over the screen and its bars, such as a Dialog, a Sheet or a ToastRegion. */
  overlay?: ReactNode;
  children: ReactNode;
}

function Phone({ platform, tab, barColor, overlay, children }: PhoneFrameProps) {
  const { colors } = useTheme();
  const { width, height, radius } = phones[platform];
  const ink = barColor ?? colors.ink;
  return (
    <ContainedOverlays>
      <View
        style={{
          width,
          height,
          overflow: 'hidden',
          borderRadius: radius,
          borderWidth: 1,
          borderColor: colors.line,
          backgroundColor: colors.ground,
        }}
      >
        <StatusBar platform={platform} color={ink} />
        {children}
        {tab !== undefined && <Tabs selected={tab} />}
        <View
          pointerEvents="none"
          style={{
            position: 'absolute',
            zIndex: 31,
            left: '50%',
            bottom: platform === 'ios' ? 8 : 10,
            width: platform === 'ios' ? 134 : 108,
            height: platform === 'ios' ? 5 : 4,
            marginLeft: platform === 'ios' ? -67 : -54,
            borderRadius: 9,
            // Over a tab bar the indicator takes the writing of the theme, not of a header.
            backgroundColor: tab === undefined ? ink : colors.ink,
          }}
        />
        {overlay}
      </View>
    </ContainedOverlays>
  );
}

/** A phone of the boards with its system bars and, with `tab`, the bar of the application. */
export function PhoneFrame(props: PhoneFrameProps) {
  const { platform, lang = 'fr' } = props;
  const [choice] = useSchemeChoice();
  const parent = useTheme();
  // Read before the effect of the first of the two themes clears it.
  const [isArrival] = useState(() => !isNavigating);
  useEffect(() => {
    isNavigating = false;
    if (isArrival) language.set(lang);
  }, [isArrival, lang]);
  const phone = <Phone {...props} />;
  return (
    <PlatformContext.Provider value={platform}>
      {/* Always there, so that choosing a theme does not remount the screen. */}
      <ThemeProvider
        scheme={choice === 'system' ? parent.scheme : choice}
        isMotionReduced={parent.isMotionReduced}
      >
        {phone}
      </ThemeProvider>
    </PlatformContext.Provider>
  );
}

/** The scrolling content of a screen, clear of the status bar and of the tab bar. */
export function PhoneScroll({
  children,
  hasTabs = true,
  style,
}: {
  children: ReactNode;
  hasTabs?: boolean;
  style?: StyleProp<ViewStyle>;
}) {
  const platform = usePlatform();
  return (
    <ScrollView
      style={{ flex: 1 }}
      showsVerticalScrollIndicator={false}
      keyboardShouldPersistTaps="handled"
      contentContainerStyle={[
        {
          paddingTop: phones[platform].top,
          paddingHorizontal: 16,
          paddingBottom: hasTabs ? (platform === 'ios' ? 128 : 132) : 44,
        },
        style,
      ]}
    >
      {children}
    </ScrollView>
  );
}
