import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  Bell,
  Check,
  CircleAlert,
  CircleCheck,
  Hand,
  Pencil,
  RefreshCw,
  WifiOff,
  X,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { Button } from '../components/Button';
import { EmptyState } from '../components/EmptyState';
import { FeatureCard } from '../components/FeatureCard';
import { Heading } from '../components/Heading';
import { KeyValue } from '../components/KeyValue';
import { Notice } from '../components/Notice';
import { PageHeader } from '../components/PageHeader';
import { ReviewCard } from '../components/ReviewCard';
import { RunList, RunRow } from '../components/RunList';
import { ServiceDrop } from '../components/ServiceDrop';
import { Skeleton } from '../components/Skeleton';
import { Stale } from '../components/Stale';
import { StatusBadge } from '../components/StatusBadge';
import { TextField } from '../components/TextField';
import { atWidth, openScreen, useWebLang, WebFrame, type WebLang, webMeta } from './frame';

type Pair = readonly [fr: string, en: string];

interface Field {
  id: string;
  label: Pair;
  value: Pair;
  /** Sent as it is, such as the issue a comment goes to. */
  isFixed?: boolean;
  isEmail?: boolean;
  isLong?: boolean;
}

interface Review {
  id: string;
  title: Pair;
  subtitle: Pair;
  mark: string;
  provider: 'gmail' | 'github';
  remaining: string;
  percent: number;
  /** What the decision does, in words. */
  sent: Pair;
  refused: Pair;
  fields: readonly Field[];
}

const waiting: readonly Review[] = [
  {
    id: 'release',
    title: ['Publication d’une release', 'Release announcement'],
    subtitle: [
      'Envoyer un mail, Gmail · déclenchée à 16:40',
      'Send an email, Gmail · started at 16:40',
    ],
    mark: 'Gm',
    provider: 'gmail',
    remaining: '2 h 48 min',
    percent: 58,
    sent: ['Le mail est parti après ton accord.', 'The email was sent after your approval.'],
    refused: ['Le mail n’est pas parti, à ta demande.', 'The email was not sent, as you asked.'],
    fields: [
      {
        id: 'to',
        label: ['À', 'To'],
        value: ['testeurs@example.com', 'testers@example.com'],
        isEmail: true,
      },
      {
        id: 'subject',
        label: ['Objet', 'Subject'],
        value: ['À tester : v2.3.8', 'To test: v2.3.8'],
      },
      {
        id: 'message',
        label: ['Message', 'Message'],
        value: [
          'Bonjour, la version v2.3.8 est en ligne. Ce qui change : correctif du crash au démarrage.',
          'Hello, version v2.3.8 is online. What changes: a fix for the crash at start.',
        ],
        isLong: true,
      },
    ],
  },
  {
    id: 'issues',
    title: ['Tri des issues', 'Issue sorting'],
    subtitle: [
      'Commenter l’issue, GitHub · déclenchée à 15:02',
      'Comment the issue, GitHub · started at 15:02',
    ],
    mark: 'Gh',
    provider: 'github',
    remaining: '23 h 10 min',
    percent: 96,
    sent: [
      'Le commentaire est parti après ton accord.',
      'The comment was posted after your approval.',
    ],
    refused: [
      'Le commentaire n’est pas parti, à ta demande.',
      'The comment was not posted, as you asked.',
    ],
    fields: [
      {
        id: 'issue',
        label: ['Issue', 'Issue'],
        value: ['#213 « Lenteur du builder »', '#213 “The builder is slow”'],
        isFixed: true,
      },
      {
        id: 'comment',
        label: ['Commentaire', 'Comment'],
        value: [
          'Merci ! On regarde ça cette semaine. Étiquette ajoutée : performance.',
          'Thanks! We look at it this week. Label added: performance.',
        ],
        isLong: true,
      },
    ],
  },
];

interface Decision {
  id: string;
  time: string;
  title: Pair;
  detail: Pair;
  isApproved: boolean;
}

const decided: readonly Decision[] = [
  {
    id: 'live',
    time: '19:02',
    title: ['Live Twitch', 'Twitch live'],
    detail: [
      'Le message Discord n’est pas parti, à ta demande.',
      'The Discord message was not sent, as you asked.',
    ],
    isApproved: false,
  },
  {
    id: 'earlier',
    time: '11:20',
    title: ['Publication d’une release', 'Release announcement'],
    detail: ['Le mail est parti après ton accord.', 'The email was sent after your approval.'],
    isApproved: true,
  },
];

interface ReviewsScreenProps {
  lang?: WebLang;
  initialView?: 'ready' | 'loading' | 'offline' | 'empty';
  initialEditing?: string;
  onNavigate?: (href: string) => void;
}

function ReviewsScreen({
  lang: forced,
  initialView = 'ready',
  initialEditing,
  onNavigate,
}: ReviewsScreenProps) {
  const [lang] = useWebLang(forced);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const say = (pair: Pair) => pair[lang === 'fr' ? 0 : 1];

  const [view, setView] = useState(initialView);
  const [pending, setPending] = useState(initialView === 'empty' ? [] : waiting);
  const [history, setHistory] = useState(initialView === 'empty' ? [] : decided);
  // What the person changed, per review and field. It is kept only for this send.
  const [edits, setEdits] = useState<Record<string, string>>({});
  const [editing, setEditing] = useState(initialEditing);
  const [isTried, setIsTried] = useState(false);
  const [said, setSaid] = useState('');

  const textOf = (review: Review, field: Field) =>
    edits[`${review.id}.${field.id}`] ?? say(field.value);

  const errorOf = (review: Review, field: Field): string | undefined => {
    const value = textOf(review, field).trim();
    if (value === '')
      return tr(
        'Ce champ ne peut pas être vide. Écris ce qui doit partir.',
        'This field cannot be empty. Write what must be sent.',
      );
    if (field.isEmail && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value))
      return tr(
        'Écris une adresse valide, comme nom@example.com.',
        'Write a valid address, such as name@example.com.',
      );
    return undefined;
  };

  const cancel = (review: Review) => {
    setEdits((all) =>
      Object.fromEntries(Object.entries(all).filter(([key]) => !key.startsWith(`${review.id}.`))),
    );
    setEditing(undefined);
    setIsTried(false);
  };

  const decide = (review: Review, isApproved: boolean) => {
    if (isApproved && review.fields.some((field) => errorOf(review, field) !== undefined)) {
      setIsTried(true);
      return;
    }
    setPending((all) => all.filter((r) => r.id !== review.id));
    setHistory((all) => [
      {
        id: review.id,
        time: '17:12',
        title: review.title,
        detail: isApproved ? review.sent : review.refused,
        isApproved,
      },
      ...all,
    ]);
    setEditing(undefined);
    setIsTried(false);
    setSaid(say(isApproved ? review.sent : review.refused));
  };

  const card = (review: Review) => {
    const isEditing = editing === review.id;
    return (
      <ReviewCard
        key={review.id}
        title={say(review.title)}
        subtitle={say(review.subtitle)}
        mark={
          <ServiceDrop
            mark={review.mark}
            provider={review.provider}
            color={review.provider === 'gmail' ? 'grenadine' : 'cassis'}
            size="lg"
          />
        }
        expiry={{
          label: tr('Expire dans', 'Expires in'),
          remaining: review.remaining,
          percent: review.percent,
          hint: tr('Sans réponse, l’étape est refusée.', 'Without an answer, the step is refused.'),
        }}
        contentLabel={tr('Ce qui partira si tu approuves', 'What will be sent if you approve')}
        isEditing={isEditing}
        actions={
          isEditing ? (
            <>
              <Button
                size="sm"
                icon={Check}
                label={tr('Approuver avec ces changements', 'Approve with these changes')}
                onPress={() => decide(review, true)}
              />
              <Button
                variant="soft"
                size="sm"
                label={tr('Annuler les changements', 'Discard the changes')}
                onPress={() => cancel(review)}
              />
            </>
          ) : (
            <>
              <Button
                size="sm"
                icon={Check}
                label={tr('Approuver', 'Approve')}
                onPress={() => decide(review, true)}
              />
              <Button
                variant="soft"
                size="sm"
                icon={Pencil}
                label={tr('Modifier puis approuver', 'Edit then approve')}
                onPress={() => {
                  setEditing(review.id);
                  setIsTried(false);
                }}
              />
              <Button
                variant="line"
                size="sm"
                icon={X}
                label={tr('Refuser', 'Refuse')}
                onPress={() => decide(review, false)}
              />
            </>
          )
        }
      >
        {isEditing ? (
          <>
            {review.fields
              .filter((field) => !field.isFixed)
              .map((field) => {
                const error = isTried ? errorOf(review, field) : undefined;
                return (
                  <TextField
                    key={field.id}
                    label={say(field.label)}
                    isMultiline={field.isLong === true}
                    value={textOf(review, field)}
                    onChange={(value) =>
                      setEdits((all) => ({ ...all, [`${review.id}.${field.id}`]: value }))
                    }
                    {...(error !== undefined && { error })}
                  />
                );
              })}
            <p className="type-caption text-ink-2">
              {tr(
                'Tes changements ne valent que pour cet envoi. L’AREA garde son réglage.',
                'Your changes only apply to this send. The AREA keeps its setting.',
              )}
            </p>
          </>
        ) : (
          <KeyValue
            rows={review.fields.map((field) => ({
              label: say(field.label),
              value: textOf(review, field),
            }))}
          />
        )}
      </ReviewCard>
    );
  };

  const count = tr(`En attente · ${pending.length}`, `Waiting · ${pending.length}`);
  const nothing: ReactNode = (
    <EmptyState
      title={tr('Rien à valider', 'Nothing to approve')}
      body={tr(
        'Quand une étape demande ton accord, elle t’attend ici. Tu peux aussi recevoir une notification, à choisir dans les réglages.',
        'When a step asks for your approval, it waits for you here. You can also get a notification, chosen in the settings.',
      )}
      action={
        <Button
          variant="soft"
          size="sm"
          icon={Bell}
          label={tr('Régler les notifications', 'Set up notifications')}
          onPress={() => (onNavigate ?? openScreen)('#/settings')}
        />
      }
    />
  );

  return (
    <WebFrame
      current="reviews"
      lang={lang}
      reviews={pending.length}
      {...(onNavigate && { onNavigate })}
    >
      <PageHeader
        title={tr('Revues', 'Reviews')}
        intro={tr(
          'Certaines étapes attendent ton accord avant de partir. Tu vois exactement ce qui sera envoyé.',
          'Some steps wait for your approval before they are sent. You see exactly what will be sent.',
        )}
      />
      <p role="status" className="sr-only">
        {said}
      </p>
      {view === 'loading' ? (
        <div aria-busy="true">
          <p role="status" className="sr-only">
            {tr('Chargement des revues', 'Loading the reviews')}
          </p>
          <Skeleton height="item" rows={5} />
        </div>
      ) : (
        <>
          {view === 'offline' && (
            <Notice
              kind="warning"
              icon={WifiOff}
              title={tr('Connexion perdue', 'Connection lost')}
              body={tr(
                'Tu vois ce qui était affiché à 14:32. Rien ne peut être modifié tant que la connexion n’est pas revenue. On réessaie toutes les 10 secondes.',
                'You see what was shown at 14:32. Nothing can be changed until the connection is back. We try again every 10 seconds.',
              )}
              action={
                <Button
                  variant="soft"
                  size="sm"
                  icon={RefreshCw}
                  label={tr('Réessayer', 'Try again')}
                  onPress={() => setView('ready')}
                />
              }
            />
          )}
          <Stale isStale={view === 'offline'}>
            {pending.length === 0 ? (
              nothing
            ) : (
              <section aria-label={count} className="flex flex-col gap-4">
                <Heading level={2}>{count}</Heading>
                {pending.map(card)}
              </section>
            )}
            {history.length > 0 && (
              <>
                <section className="flex flex-col gap-4">
                  <Heading level={2}>{tr('Décidées récemment', 'Recently decided')}</Heading>
                  <RunList label={tr('Décidées récemment', 'Recently decided')} isDivided>
                    {history.map((decision) => (
                      <RunRow
                        key={decision.id}
                        time={decision.time}
                        title={say(decision.title)}
                        subtitle={say(decision.detail)}
                        status={
                          decision.isApproved ? (
                            <StatusBadge
                              kind="ok"
                              icon={CircleCheck}
                              label={tr('Approuvée', 'Approved')}
                            />
                          ) : (
                            <StatusBadge
                              kind="neutral"
                              icon={Hand}
                              label={tr('Refusée par toi', 'Refused by you')}
                            />
                          )
                        }
                      />
                    ))}
                  </RunList>
                </section>
                <div className="grid grid-cols-2 gap-4 max-md:grid-cols-1">
                  <FeatureCard
                    icon={Hand}
                    tone="litchi"
                    layout="inline"
                    isOutlined
                    level={3}
                    title={tr('Refusée', 'Refused')}
                    separator={tr(' : ', ': ')}
                  >
                    {tr(
                      'c’est toi qui as dit non. Rien n’est cassé, l’AREA repartira normalement la prochaine fois.',
                      'you said no. Nothing is broken, the AREA will run as usual next time.',
                    )}
                  </FeatureCard>
                  <FeatureCard
                    icon={CircleAlert}
                    tone="grenadine"
                    layout="inline"
                    isOutlined
                    level={3}
                    title={tr('Échouée', 'Failed')}
                    separator={tr(' : ', ': ')}
                  >
                    {tr(
                      'quelque chose a cassé en route. Elle apparaît dans l’historique, avec ce qu’il faut faire.',
                      'something broke on the way. It shows in the history, with what to do.',
                    )}
                  </FeatureCard>
                </div>
              </>
            )}
          </Stale>
        </>
      )}
    </WebFrame>
  );
}

const meta = {
  title: 'Web/Screens/Reviews',
  component: ReviewsScreen,
  ...webMeta,
} satisfies Meta<typeof ReviewsScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { render: (args) => <ReviewsScreen {...args} /> };
export const English: Story = { args: { lang: 'en' } };
export const Editing: Story = { args: { initialEditing: 'release' } };
export const Loading: Story = { args: { initialView: 'loading' } };
export const Offline: Story = { args: { initialView: 'offline' } };
export const Empty: Story = { args: { initialView: 'empty' } };
export const Tablet820: Story = atWidth('tablet820');
export const Phone390: Story = atWidth('phone390');
export const Phone320: Story = atWidth('phone320');
