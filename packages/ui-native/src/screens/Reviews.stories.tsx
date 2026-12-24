import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Ban, CircleCheck, ExternalLink } from 'lucide-react-native';
import { useState } from 'react';
import { View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { Button } from '../components/Button';
import { Card } from '../components/Card';
import { Heading } from '../components/Heading';
import { KeyValue } from '../components/KeyValue';
import { List, ListRow } from '../components/ListRow';
import { ScreenTitle } from '../components/ScreenTitle';
import { ServiceDrop } from '../components/ServiceDrop';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { ToastRegion } from '../components/Toast';
import { createToasts } from '../components/toasts';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  PhoneScroll,
  screenParameters,
  useCopy,
  useGo,
  useLang,
} from './frame';
import { Deadline, type ReviewId, reviews } from './review-sample';

const copy = {
  fr: {
    back: 'Retour au profil',
    title: 'Revues',
    intro:
      'Ces étapes attendent ton accord avant de partir. Tu vois ici ce qui partira ; tu réponds sur le web.',
    waiting: (count: number) => `En attente · ${count}`,
    sent: 'Ce qui partira',
    answer: 'Répondre sur le web',
    all: 'Tout voir',
    seeAll: (name: string) => `Tout voir : ${name}`,
    opening: 'Ouverture de area.example.com/reviews dans le navigateur.',
    decided: 'Décidées récemment',
    live: 'Live Twitch',
    release: 'Publication d’une release',
    refusedText: 'Le message n’est pas parti, à ta demande.',
    approvedText: 'Le mail est parti après ton accord.',
    refused: 'Refusée',
    approved: 'Approuvée',
    note: 'Une revue refusée n’est pas une erreur : c’est toi qui as dit non. Les échecs, eux, sont dans l’historique.',
    toasts: 'Messages',
    close: 'Fermer',
  },
  en: {
    back: 'Back to the profile',
    title: 'Reviews',
    intro:
      'These steps wait for your approval before they go. You see here what will be sent; you answer on the web.',
    waiting: (count: number) => `Waiting · ${count}`,
    sent: 'What will be sent',
    answer: 'Answer on the web',
    all: 'See all',
    seeAll: (name: string) => `See all: ${name}`,
    opening: 'Opening area.example.com/reviews in the browser.',
    decided: 'Decided recently',
    live: 'Live Twitch',
    release: 'Release announcement',
    refusedText: 'The message was not sent, as you asked.',
    approvedText: 'The mail was sent after your approval.',
    refused: 'Refused',
    approved: 'Approved',
    note: 'A refused review is not an error: you said no. Failures are in the history.',
    toasts: 'Messages',
    close: 'Close',
  },
};

const ids: ReviewId[] = ['release', 'issues'];

interface Props {
  platform: PhonePlatform;
  lang?: Lang;
}

function ReviewsContent() {
  const t = useCopy(copy);
  const [lang] = useLang();
  const go = useGo();
  const [toasts] = useState(createToasts);
  return (
    <>
      <PhoneScroll style={{ gap: 14 }}>
        <AppBar backLabel={t.back} onBack={() => go('profile')} />
        <ScreenTitle size="md">{t.title}</ScreenTitle>
        <Text>{t.intro}</Text>
        <Heading level={2} size="subtitle">
          {t.waiting(ids.length)}
        </Heading>
        {ids.map((id) => {
          const review = reviews[lang][id];
          return (
            <Card key={id}>
              <View style={{ flexDirection: 'row', alignItems: 'center', gap: 12 }}>
                <ServiceDrop mark={review.mark} provider={review.provider} color={review.color} />
                <View style={{ flex: 1 }}>
                  <Heading level={3} size="card">
                    {review.name}
                  </Heading>
                  <Text variant="label" tone="muted">
                    {`${review.step} · ${review.when}`}
                  </Text>
                </View>
              </View>
              <Deadline lang={lang} review={review} />
              <Card variant="soft" isNested>
                <Text variant="label" tone="muted">
                  {t.sent}
                </Text>
                <KeyValue layout="stacked" rows={[...review.summary]} />
              </Card>
              <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
                <Button
                  size="sm"
                  icon={ExternalLink}
                  label={t.answer}
                  onPress={() => toasts.show({ message: t.opening })}
                />
                <Button
                  size="sm"
                  variant="soft"
                  label={t.all}
                  accessibilityHint={t.seeAll(review.name)}
                  onPress={() => go('reviewdetail', id === 'issues' ? 'issues' : undefined)}
                />
              </View>
            </Card>
          );
        })}
        <List title={t.decided}>
          <ListRow
            key="live"
            title={t.live}
            subtitle={`19:02 · ${t.refusedText}`}
            trailing={<StatusBadge kind="neutral" icon={Ban} label={t.refused} />}
            onPress={() => go('run')}
            hasChevron={false}
          />
          <ListRow
            key="release"
            title={t.release}
            subtitle={`11:20 · ${t.approvedText}`}
            trailing={<StatusBadge kind="ok" icon={CircleCheck} label={t.approved} />}
            onPress={() => go('run')}
            hasChevron={false}
          />
        </List>
        <Text variant="caption" tone="muted">
          {t.note}
        </Text>
      </PhoneScroll>
      <ToastRegion toasts={toasts} label={t.toasts} closeLabel={t.close} />
    </>
  );
}

function ReviewsScreen({ platform, lang }: Props) {
  return (
    <PhoneFrame platform={platform} tab="profile" {...(lang && { lang })}>
      <ReviewsContent />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/Reviews',
  component: ReviewsScreen,
  parameters: screenParameters,
} satisfies Meta<typeof ReviewsScreen>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };
