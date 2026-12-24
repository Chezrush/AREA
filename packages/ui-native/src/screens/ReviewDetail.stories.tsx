import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Copy, ExternalLink } from 'lucide-react-native';
import { useState } from 'react';
import { View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { Button } from '../components/Button';
import { Card } from '../components/Card';
import { Heading } from '../components/Heading';
import { KeyValue } from '../components/KeyValue';
import { ScreenTitle } from '../components/ScreenTitle';
import { ServiceDrop } from '../components/ServiceDrop';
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
    back: 'Retour aux revues',
    ifYou: 'Ce qui partira si tu approuves',
    answer: 'Répondre sur le web',
    copy: 'Copier le lien',
    copied: 'Lien copié.',
    opening: 'Ouverture de area.example.com/reviews dans le navigateur.',
    note: 'Approuver, modifier puis approuver, ou refuser : tout se fait sur le web, où tu vois l’exécution entière.',
    toasts: 'Messages',
    close: 'Fermer',
  },
  en: {
    back: 'Back to the reviews',
    ifYou: 'What is sent if you approve',
    answer: 'Answer on the web',
    copy: 'Copy the link',
    copied: 'Link copied.',
    opening: 'Opening area.example.com/reviews in the browser.',
    note: 'Approve, edit then approve, or refuse: all of it on the web, where you see the whole run.',
    toasts: 'Messages',
    close: 'Close',
  },
};

interface Props {
  platform: PhonePlatform;
  review?: ReviewId;
  lang?: Lang;
}

function DetailContent({ review: id = 'release' }: Pick<Props, 'review'>) {
  const t = useCopy(copy);
  const [lang] = useLang();
  const go = useGo();
  const [toasts] = useState(createToasts);
  const review = reviews[lang][id];
  return (
    <>
      <PhoneScroll style={{ gap: 14 }}>
        <AppBar backLabel={t.back} onBack={() => go('reviews')} />
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: 12 }}>
          <ServiceDrop mark={review.mark} provider={review.provider} color={review.color} />
          <View style={{ flex: 1 }}>
            <Text variant="label" tone="muted">
              {review.step}
            </Text>
            <Text variant="label" tone="muted">
              {review.started}
            </Text>
          </View>
        </View>
        <ScreenTitle size="xs">{review.name}</ScreenTitle>
        <Card>
          <Heading level={2} size="page">
            {review.big}
          </Heading>
          <Deadline lang={lang} review={review} />
        </Card>
        <Heading level={2} size="card">
          {t.ifYou}
        </Heading>
        <Card>
          <KeyValue layout="stacked" rows={[...review.full]} />
        </Card>
        <Button
          icon={ExternalLink}
          label={t.answer}
          isFullWidth
          onPress={() => toasts.show({ message: t.opening })}
        />
        <Button
          variant="soft"
          icon={Copy}
          label={t.copy}
          isFullWidth
          onPress={() => toasts.show({ kind: 'success', message: t.copied })}
        />
        <Text variant="caption" tone="muted" isCentered>
          {t.note}
        </Text>
      </PhoneScroll>
      <ToastRegion toasts={toasts} label={t.toasts} closeLabel={t.close} />
    </>
  );
}

function ReviewDetailScreen({ platform, review, lang }: Props) {
  return (
    <PhoneFrame platform={platform} tab="profile" {...(lang && { lang })}>
      <DetailContent {...(review && { review })} />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/ReviewDetail',
  component: ReviewDetailScreen,
  parameters: screenParameters,
} satisfies Meta<typeof ReviewDetailScreen>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const IssuesIos: Story = { args: { platform: 'ios', review: 'issues' } };
export const IssuesAndroid: Story = { args: { platform: 'android', review: 'issues' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };
