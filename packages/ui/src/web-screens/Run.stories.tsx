import type { Meta, StoryObj } from '@storybook/react-vite';
import { Pencil, RefreshCw, Split } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Button } from '../components/Button';
import { Disclosure } from '../components/Disclosure';
import { KeyValue } from '../components/KeyValue';
import { Notice } from '../components/Notice';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import type { Provider } from '../components/ProviderLogo';
import { RunTimeline, type TimelineStep } from '../components/RunTimeline';
import type { RunState } from '../components/run-status';
import { runStatus } from '../components/run-status';
import { ServiceDrop } from '../components/ServiceDrop';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import type { Tone } from '../components/tones';
import { atWidth, useWebLang, WebFrame, type WebLang, webHref, webMeta } from './frame';

const words = {
  fr: {
    title: 'Publication d’une release',
    back: 'Historique',
    steps: 'Étapes de l’exécution',
    okBadge: 'Réussie, 6 étapes sur 6',
    failBadge: 'Échouée à l’étape 4 sur 6',
    runBadge: 'En cours, étape 4 sur 6',
    date: 'Jeudi 17 décembre à',
    duration: 'Durée :',
    refused: 'Gmail a refusé l’envoi',
    refusedBody:
      'Le mail aux testeurs n’est pas parti, donc l’événement et la tâche non plus. Le détail est à l’étape 4.',
    relaunch: 'Relancer',
    relaunching: 'Relance en cours…',
    ok: 'Réussie',
    failed: 'Échouée',
    running: 'En cours',
    skipped: 'Pas lancée',
    true: 'Vraie',
    received: 'Reçu',
    produced: 'Produit',
    once: '1 essai',
    thrice: '3 essais',
    threeIn: '3 essais en 6 min',
    notRun: 'L’étape d’avant a échoué : celle-ci n’a pas tourné.',
    waiting: 'En attente de l’étape d’avant.',
    elseNote: 'Sinon : rien à faire, branche non utilisée',
    explain:
      'Gmail a refusé l’envoi : la boîte lea@example.com a atteint sa limite de mails pour aujourd’hui. On a réessayé 3 fois. Les deux étapes suivantes n’ont pas tourné.',
    advice:
      'La limite se remet à zéro vers 9:00 demain. Tu peux relancer maintenant si tu as libéré de la place, ou attendre.',
    technical: 'Détail technique',
    openStep: 'Ouvrir l’étape dans le builder',
    open: 'Ouvrir dans le builder',
    summary: 'Résumé',
    triggeredBy: 'Déclenchée par',
    release: 'GitHub, release',
    total: 'Durée totale',
    stepCount: 'Étapes',
    okCount: '6 réussies',
    failCount: '3 réussies, 1 échouée, 2 pas lancées',
    runCount: '3 réussies, 1 en cours, 2 en attente',
    id: 'Identifiant',
  },
  en: {
    title: 'Release announcement',
    back: 'History',
    steps: 'Steps of the run',
    okBadge: 'Succeeded, 6 steps of 6',
    failBadge: 'Failed at step 4 of 6',
    runBadge: 'Running, step 4 of 6',
    date: 'Thursday 17 December at',
    duration: 'Duration:',
    refused: 'Gmail refused to send',
    refusedBody:
      'The mail to the testers did not leave, so neither did the event and the task. See step 4.',
    relaunch: 'Run again',
    relaunching: 'Running again…',
    ok: 'Succeeded',
    failed: 'Failed',
    running: 'Running',
    skipped: 'Not run',
    true: 'True',
    received: 'Received',
    produced: 'Produced',
    once: '1 attempt',
    thrice: '3 attempts',
    threeIn: '3 attempts in 6 min',
    notRun: 'The step before failed: this one did not run.',
    waiting: 'Waiting for the step before.',
    elseNote: 'Otherwise: nothing to do, branch not used',
    explain:
      'Gmail refused to send: the mailbox lea@example.com reached its limit of mails for today. We tried 3 times. The two next steps did not run.',
    advice:
      'The limit resets around 9:00 tomorrow. You can run again now if you made room, or wait.',
    technical: 'Technical detail',
    openStep: 'Open the step in the builder',
    open: 'Open in the builder',
    summary: 'Summary',
    triggeredBy: 'Triggered by',
    release: 'GitHub, release',
    total: 'Total duration',
    stepCount: 'Steps',
    okCount: '6 succeeded',
    failCount: '3 succeeded, 1 failed, 2 not run',
    runCount: '3 succeeded, 1 running, 2 waiting',
    id: 'Identifier',
  },
};

type Outcome = 'succeeded' | 'failed' | 'running';

interface Definition {
  id: string;
  mark: string;
  provider?: Provider;
  color: Tone;
  title: Record<WebLang, string>;
  subtitle: Record<WebLang, string>;
  duration: string;
  received: readonly [Record<WebLang, string>, Record<WebLang, string>][];
  produced: readonly [Record<WebLang, string>, Record<WebLang, string>][];
}

const same = (text: string) => ({ fr: text, en: text });
const pair = (fr: string, en: string) => ({ fr, en });

const definitions = (version: string): readonly Definition[] => [
  {
    id: 'trigger',
    mark: 'Gh',
    provider: 'github',
    color: 'cassis',
    title: pair('Une release est publiée', 'A release is published'),
    subtitle: same('GitHub · lea-martin/area'),
    duration: '0,3',
    received: [
      [pair('Dépôt', 'Repository'), same('lea-martin/area')],
      [same('Version'), same(version)],
      [pair('Préversion', 'Pre-release'), pair('non', 'no')],
      [same('Notes'), pair('Nouveau builder, mode sombre', 'New builder, dark mode')],
    ],
    produced: [[pair('Lien', 'Link'), same(`github.example/lea-martin/area/releases/${version}`)]],
  },
  {
    id: 'condition',
    mark: '',
    color: 'litchi',
    title: pair('Ce n’est pas une préversion', 'This is not a pre-release'),
    subtitle: same('Condition'),
    duration: '0,01',
    received: [[pair('Préversion', 'Pre-release'), pair('non', 'no')]],
    produced: [
      [
        pair('Résultat', 'Result'),
        pair('Oui : on continue par « Si oui »', 'Yes: we go on with “If yes”'),
      ],
    ],
  },
  {
    id: 'discord',
    mark: 'Di',
    provider: 'discord',
    color: 'mandarine',
    title: pair('Envoyer un message', 'Send a message'),
    subtitle: same('Discord · #annonces'),
    duration: '0,8',
    received: [
      [pair('Salon', 'Channel'), same('#annonces')],
      [same('Message'), pair(`La version ${version} est en ligne !`, `Version ${version} is out!`)],
    ],
    produced: [
      [pair('Lien du message', 'Message link'), same('discord.com/channels/…/1185')],
      [pair('Envoyé à', 'Sent at'), same('14:32:04')],
    ],
  },
  {
    id: 'gmail',
    mark: 'Gm',
    provider: 'gmail',
    color: 'mandarine',
    title: pair('Envoyer un mail', 'Send a mail'),
    subtitle: pair('Gmail · aux testeurs', 'Gmail · to the testers'),
    duration: '1,2',
    received: [
      [pair('À', 'To'), same('testers@example.com')],
      [pair('Objet', 'Subject'), pair(`À tester : ${version}`, `To test: ${version}`)],
    ],
    produced: [
      [pair('Lien du mail', 'Mail link'), same('mail.google.com/…/18c7')],
      [pair('Envoyé à', 'Sent at'), same('14:32:05')],
    ],
  },
  {
    id: 'calendar',
    mark: 'Gc',
    color: 'mandarine',
    title: pair('Créer un événement', 'Create an event'),
    subtitle: pair('Google Calendar · Déploiement', 'Google Calendar · Deployment'),
    duration: '0,6',
    received: [
      [pair('Titre', 'Title'), pair(`Déploiement ${version}`, `Deployment ${version}`)],
      [pair('Quand', 'When'), pair('Jeudi 17 déc., 16:00', 'Thu 17 Dec, 4:00 PM')],
    ],
    produced: [[pair('Lien de l’événement', 'Event link'), same('calendar.google.com/…/7k2')]],
  },
  {
    id: 'todo',
    mark: 'Td',
    color: 'mandarine',
    title: pair('Ajouter une tâche', 'Add a task'),
    subtitle: pair('Microsoft To Do · Vérifier la prod', 'Microsoft To Do · Check production'),
    duration: '0,4',
    received: [
      [pair('Liste', 'List'), same('Production')],
      [pair('Tâche', 'Task'), pair('Vérifier la prod', 'Check production')],
    ],
    produced: [[pair('Lien de la tâche', 'Task link'), same('to-do.office.com/…/AQMk')]],
  },
];

/** The step Gmail refuses in a failed run. */
const BROKEN = 3;

export interface RunProps {
  outcome?: 'succeeded' | 'failed';
  lang?: WebLang;
  onNavigate?: (href: string) => void;
}

export function Run({ outcome = 'succeeded', lang: forced, onNavigate }: RunProps) {
  const [lang] = useWebLang(forced);
  const t = words[lang];
  const [state, setState] = useState<Outcome>(outcome);
  const version = outcome === 'failed' ? 'v2.3.9' : 'v2.4.0';

  // Running again, the mail leaves this time.
  useEffect(() => {
    if (state !== 'running') return;
    const done = setTimeout(() => setState('succeeded'), 2000);
    return () => clearTimeout(done);
  }, [state]);

  const relaunch = () => setState('running');
  const stateOf = (index: number): RunState => {
    if (state === 'succeeded' || index < BROKEN) return 'succeeded';
    if (index > BROKEN) return state === 'failed' ? 'skipped' : 'queued';
    return state;
  };

  const steps: TimelineStep[] = definitions(version).map((step, index) => {
    const current = stateOf(index);
    const ran = current === 'succeeded';
    const broken = index === BROKEN && state === 'failed';
    const rows = (values: Definition['received']) =>
      values.map(([label, value]) => ({ label: label[lang], value: value[lang] }));
    return {
      id: step.id,
      title: step.title[lang],
      subtitle: step.subtitle[lang],
      state: current,
      stateLabel:
        current === 'succeeded'
          ? index === 1
            ? t.true
            : t.ok
          : current === 'queued' || current === 'skipped'
            ? t.skipped
            : current === 'failed'
              ? t.failed
              : t.running,
      mark: (
        <ServiceDrop
          mark={step.mark}
          color={ran || broken ? (broken ? 'grenadine' : step.color) : 'off'}
          {...(step.provider && { provider: step.provider })}
          {...(index === 1 && { icon: Split })}
        />
      ),
      ...(ran && {
        time: `${lang === 'fr' ? step.duration : step.duration.replace(',', '.')} s`,
        attempts: t.once,
        panels: [
          { title: t.received, rows: rows(step.received) },
          { title: t.produced, rows: rows(step.produced) },
        ],
      }),
      ...(index === 1 && ran && { note: t.elseNote }),
      ...(index > BROKEN &&
        !ran && {
          detail: (
            <p className="type-label text-ink-2">{state === 'failed' ? t.notRun : t.waiting}</p>
          ),
        }),
      ...(broken && {
        time: t.threeIn,
        attempts: t.thrice,
        panels: [
          { title: t.received, rows: rows(step.received) },
          {
            title: t.produced,
            rows: [
              {
                label: t.produced,
                value: lang === 'fr' ? 'Rien : le mail n’est pas parti' : 'Nothing: no mail left',
              },
            ],
          },
        ],
        detail: (
          <div className="flex flex-col gap-3">
            <p className="type-body-strong">{t.explain}</p>
            <Text tone="muted">{t.advice}</Text>
            <Disclosure title={t.technical}>
              <code>gmail.users.messages.send → 429 userRateLimitExceeded (3/3), ex_7Hq2kV9</code>
            </Disclosure>
            <div className="flex flex-wrap gap-[10px]">
              <Button size="sm" icon={RefreshCw} label={t.relaunch} onPress={relaunch} />
              <Button
                size="sm"
                variant="soft"
                icon={Pencil}
                label={t.openStep}
                href={webHref('builder')}
              />
            </div>
          </div>
        ),
      }),
    };
  });

  const badge = {
    succeeded: t.okBadge,
    failed: t.failBadge,
    running: t.runBadge,
  }[state];
  const total =
    state === 'failed'
      ? '6 min 2 s'
      : state === 'running'
        ? '…'
        : lang === 'fr'
          ? '3,3 s'
          : '3.3 s';

  return (
    <WebFrame current="history" lang={lang} {...(onNavigate && { onNavigate })}>
      <PageHeader
        size="page"
        back={{ href: webHref('history'), label: t.back }}
        title={t.title}
        meta={
          <>
            <span role="status">
              <StatusBadge {...runStatus[state]} label={badge} />
            </span>
            <span className="text-ink">
              {t.date} {outcome === 'failed' ? '09:10' : '14:32'}
            </span>
            <span>
              {t.duration} {total}
            </span>
          </>
        }
      />
      {state === 'failed' && (
        <Notice
          kind="danger"
          title={t.refused}
          body={t.refusedBody}
          action={<Button size="sm" icon={RefreshCw} label={t.relaunch} onPress={relaunch} />}
        />
      )}
      <RunTimeline label={t.steps} steps={steps} />
      <div className="w-full max-w-[340px]">
        <Panel title={t.summary}>
          <KeyValue
            rows={[
              { label: t.triggeredBy, value: `${t.release} ${version}` },
              { label: t.total, value: total },
              {
                label: t.stepCount,
                value: { succeeded: t.okCount, failed: t.failCount, running: t.runCount }[state],
              },
              { label: t.id, value: outcome === 'failed' ? 'ex_7Hq2kV9' : 'ex_9Lm4pQ1' },
            ]}
          />
          {state !== 'succeeded' && (
            <Button
              size="sm"
              isFullWidth
              icon={RefreshCw}
              label={state === 'running' ? t.relaunching : t.relaunch}
              isDisabled={state === 'running'}
              onPress={relaunch}
            />
          )}
          <Button
            size="sm"
            variant="soft"
            isFullWidth
            icon={Pencil}
            label={t.open}
            href={webHref('builder')}
          />
        </Panel>
      </div>
    </WebFrame>
  );
}

// The component is exported for the tests: it is not a story.
const meta: Meta = { title: 'Web/Screens/Run', excludeStories: ['Run'], ...webMeta };

export default meta;

export const Default: StoryObj<RunProps> = { render: (args) => <Run {...args} /> };
export const Failed: StoryObj = { render: () => <Run outcome="failed" /> };
export const English: StoryObj = { render: () => <Run outcome="failed" lang="en" /> };
export const Phone: StoryObj = { render: () => <Run outcome="failed" />, ...atWidth('phone390') };
export const Narrow: StoryObj = { render: () => <Run />, ...atWidth('phone320') };
