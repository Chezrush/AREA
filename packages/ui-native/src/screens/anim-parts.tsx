/** What the three animation screens share: the controls of the demo and its written rules. */
import { RotateCw } from 'lucide-react-native';
import { type ReactNode, useState } from 'react';
import { View } from 'react-native';
import { Button } from '../components/Button';
import { CheckList } from '../components/CheckList';
import { Heading } from '../components/Heading';
import { KeyValue } from '../components/KeyValue';
import { List, ListRow } from '../components/ListRow';
import { ScreenTitle } from '../components/ScreenTitle';
import { Switch } from '../components/Switch';
import { Text } from '../components/Text';
import { ThemeProvider, useTheme } from '../theme';
import { type Lang, PhoneFrame, type PhonePlatform, PhoneScroll, useCopy } from './frame';

const copy = {
  fr: {
    animation: 'Animation',
    replay: 'Rejouer',
    reduced: 'Mouvement réduit',
    duration: 'Durée',
    curves: 'Courbes',
    phases: 'Phase par phase',
    reducedRules: 'Version réduite',
    never: 'Ne retarde jamais',
    applies: 'Appliqué',
    denied: 'Non appliqué',
  },
  en: {
    animation: 'Animation',
    replay: 'Replay',
    reduced: 'Reduced motion',
    duration: 'Duration',
    curves: 'Curves',
    phases: 'Phase by phase',
    reducedRules: 'Reduced version',
    never: 'Never delays',
    applies: 'Applied',
    denied: 'Not applied',
  },
};

/** What a board says of its animation. */
export interface Rules {
  title: string;
  lead: string;
  duration: string;
  curves: string;
  phases: readonly (readonly [title: string, when: string])[];
  reduced: readonly string[];
  never: readonly string[];
}

export interface AnimScreenProps {
  platform: PhonePlatform;
  lang?: Lang;
  /** Starts with reduced motion. */
  isReduced?: boolean;
}

function Content({
  rules,
  isReduced = false,
  children,
}: {
  rules: Record<Lang, Rules>;
  isReduced?: boolean;
  children: ReactNode;
}) {
  const t = useCopy(copy);
  const r = useCopy(rules);
  const theme = useTheme();
  const [isAsked, setAsked] = useState(isReduced);
  const [run, setRun] = useState(0);
  return (
    // Forced on by the switch; off, the screen follows the system.
    <ThemeProvider scheme={theme.scheme} isMotionReduced={isAsked || theme.isMotionReduced}>
      <PhoneScroll hasTabs={false} style={{ gap: 20 }}>
        <View style={{ gap: 6 }}>
          <Text variant="caption" tone="muted">
            {t.animation}
          </Text>
          <ScreenTitle size="xs">{r.title}</ScreenTitle>
          <Text>{r.lead}</Text>
        </View>
        <View key={run}>{children}</View>
        <View
          style={{
            flexDirection: 'row',
            flexWrap: 'wrap',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
          }}
        >
          <Button
            label={t.replay}
            icon={RotateCw}
            variant="ink"
            size="sm"
            onPress={() => setRun(run + 1)}
          />
          <Switch label={t.reduced} showLabel isSelected={isAsked} onChange={setAsked} />
        </View>
        <KeyValue
          rows={[
            { label: t.duration, value: r.duration },
            { label: t.curves, value: r.curves },
          ]}
        />
        <Heading level={2}>{t.phases}</Heading>
        <List label={t.phases}>
          {r.phases.map(([title, when]) => (
            <ListRow key={title} title={title} subtitle={when} />
          ))}
        </List>
        {(
          [
            [t.reducedRules, r.reduced],
            [t.never, r.never],
          ] as const
        ).map(([title, items]) => (
          <View key={title} style={{ gap: 10 }}>
            <Heading level={2}>{title}</Heading>
            <CheckList
              allowedLabel={t.applies}
              deniedLabel={t.denied}
              items={items.map((label) => ({ label }))}
            />
          </View>
        ))}
      </PhoneScroll>
    </ThemeProvider>
  );
}

/** A phone that plays one animation. `children` is the demonstration, mounted again on replay. */
export function AnimPhone({
  platform,
  lang,
  isReduced,
  rules,
  children,
}: AnimScreenProps & { rules: Record<Lang, Rules>; children: ReactNode }) {
  return (
    <PhoneFrame platform={platform} {...(lang && { lang })}>
      <Content rules={rules} {...(isReduced !== undefined && { isReduced })}>
        {children}
      </Content>
    </PhoneFrame>
  );
}
