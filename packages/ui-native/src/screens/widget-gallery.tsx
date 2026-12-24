/** The page a gallery of widgets or of activities is laid out on, for the stories only. */
import { type ReactNode, useEffect, useState } from 'react';
import { Platform, View } from 'react-native';
import { Heading } from '../components/Heading';
import { Text } from '../components/Text';
import { useTheme } from '../theme';
import { type Lang, openStory, useLang } from './frame';

/** Parameters of every gallery story: not a phone, but both themes side by side. */
export const galleryParameters = { screen: true, layout: 'padded' } as const;

/** Sets the language the story starts in. */
export function useStoryLang(lang: Lang = 'fr') {
  const [, setLang] = useLang();
  useEffect(() => setLang(lang), [lang, setLang]);
}

/**
 * Where a touch on a surface leads: it opens that screen of the preview, and says so under the
 * title.
 */
export function useOpens() {
  const [opened, setOpened] = useState<string>();
  const open = (words: string, screen: string, state?: string) => {
    setOpened(words);
    const platform = Platform.OS === 'android' ? 'android' : 'ios';
    openStory(`mobile-screens-${screen}--${state ? `${state}-` : ''}${platform}`);
  };
  return [opened, open] as const;
}

export function Gallery({
  title,
  opened,
  openedLabel,
  children,
}: {
  title: string;
  opened?: string | undefined;
  openedLabel?: (screen: string) => string;
  children: ReactNode;
}) {
  const { colors } = useTheme();
  return (
    <View
      style={{ width: 860, maxWidth: '100%', padding: 24, gap: 24, backgroundColor: colors.ground }}
    >
      <Heading level={1} size="section">
        {title}
      </Heading>
      <View accessibilityLiveRegion="polite">
        {opened !== undefined && openedLabel && <Text tone="muted">{openedLabel(opened)}</Text>}
      </View>
      {children}
    </View>
  );
}

/** One state of a board: its name and the formats side by side. */
export function Shelf({ title, children }: { title: string; children: ReactNode }) {
  return (
    <View style={{ gap: 12 }}>
      <Heading level={2} size="subtitle">
        {title}
      </Heading>
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', alignItems: 'flex-start', gap: 20 }}>
        {children}
      </View>
    </View>
  );
}

/** A surface with the name of its format above it. */
export function Format({ name, children }: { name: string; children: ReactNode }) {
  return (
    <View style={{ gap: 6 }}>
      <Text variant="label" tone="muted">
        {name}
      </Text>
      {children}
    </View>
  );
}
