/** Sample reviews of the screens, for the stories only. */
import { Hourglass } from 'lucide-react-native';
import { View } from 'react-native';
import { Meter } from '../components/Meter';
import type { Provider } from '../components/ProviderLogo';
import { Text } from '../components/Text';
import type { Lang } from './frame';

export type ReviewId = 'release' | 'issues';

interface Review {
  mark: string;
  provider: Provider;
  color: 'grenadine' | 'cassis';
  name: string;
  step: string;
  when: string;
  started: string;
  left: string;
  big: string;
  /** Minutes left, out of the minutes given. */
  minutes: number;
  summary: readonly { label: string; value: string }[];
  full: readonly { label: string; value: string }[];
}

const given = 24 * 60;

export const reviews: Record<Lang, Record<ReviewId, Review>> = {
  fr: {
    release: {
      mark: 'Gm',
      provider: 'gmail',
      color: 'grenadine',
      name: 'Publication d’une release',
      step: 'Étape 4 · Envoyer un mail, Gmail',
      when: 'hier à 16:40',
      started: 'déclenchée hier à 16:40',
      left: '2 h 48 min',
      big: '2 h 48',
      minutes: 168,
      summary: [
        { label: 'À', value: 'testers@example.com' },
        { label: 'Objet', value: 'À tester : v2.3.8' },
      ],
      full: [
        { label: 'À', value: 'testers@example.com' },
        { label: 'Objet', value: 'À tester : v2.3.8' },
        {
          label: 'Message',
          value:
            'Bonjour, la version v2.3.8 est en ligne. Ce qui change : correctif du crash au démarrage.',
        },
      ],
    },
    issues: {
      mark: 'Gh',
      provider: 'github',
      color: 'cassis',
      name: 'Tri des issues',
      step: 'Étape 3 · Commenter l’issue, GitHub',
      when: 'aujourd’hui à 15:02',
      started: 'déclenchée aujourd’hui à 15:02',
      left: '23 h 10 min',
      big: '23 h 10',
      minutes: 1390,
      summary: [
        { label: 'Issue', value: '#213 « Lenteur du builder »' },
        {
          label: 'Commentaire',
          value: 'Merci ! On regarde ça cette semaine. Étiquette ajoutée : performance.',
        },
      ],
      full: [
        { label: 'Issue', value: '#213 « Lenteur du builder »' },
        {
          label: 'Commentaire',
          value: 'Merci ! On regarde ça cette semaine. Étiquette ajoutée : performance.',
        },
      ],
    },
  },
  en: {
    release: {
      mark: 'Gm',
      provider: 'gmail',
      color: 'grenadine',
      name: 'Release announcement',
      step: 'Step 4 · Send a mail, Gmail',
      when: 'yesterday at 16:40',
      started: 'started yesterday at 16:40',
      left: '2 h 48 min',
      big: '2 h 48',
      minutes: 168,
      summary: [
        { label: 'To', value: 'testers@example.com' },
        { label: 'Subject', value: 'To test: v2.3.8' },
      ],
      full: [
        { label: 'To', value: 'testers@example.com' },
        { label: 'Subject', value: 'To test: v2.3.8' },
        {
          label: 'Message',
          value: 'Hello, version v2.3.8 is out. What changes: the crash at startup is fixed.',
        },
      ],
    },
    issues: {
      mark: 'Gh',
      provider: 'github',
      color: 'cassis',
      name: 'Issue triage',
      step: 'Step 3 · Comment the issue, GitHub',
      when: 'today at 15:02',
      started: 'started today at 15:02',
      left: '23 h 10 min',
      big: '23 h 10',
      minutes: 1390,
      summary: [
        { label: 'Issue', value: '#213 “The builder is slow”' },
        { label: 'Comment', value: 'Thanks! We look at it this week. Label added: performance.' },
      ],
      full: [
        { label: 'Issue', value: '#213 “The builder is slow”' },
        { label: 'Comment', value: 'Thanks! We look at it this week. Label added: performance.' },
      ],
    },
  },
};

const words = {
  fr: { expires: 'Expire dans', silent: 'Sans réponse, l’étape est refusée et rien ne part.' },
  en: {
    expires: 'Expires in',
    silent: 'Without an answer the step is refused and nothing is sent.',
  },
};

/** How long a review has left, and what happens when nobody answers. */
export function Deadline({ lang, review }: { lang: Lang; review: Review }) {
  const t = words[lang];
  return (
    <View style={{ gap: 8 }}>
      <Meter
        label={`${t.expires} ${review.left}`}
        icon={Hourglass}
        value={review.minutes}
        max={given}
        valueLabel={review.left}
        isValueHidden
        tone="danger"
      />
      <Text variant="caption" tone="muted">
        {t.silent}
      </Text>
    </View>
  );
}
