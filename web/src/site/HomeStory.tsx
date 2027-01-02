import {
  Button,
  Heading,
  Highlight,
  Icon,
  providerLogos,
  RunList,
  RunRow,
  runStatus,
  StatusBadge,
  StepConnector,
} from '@area/ui';
import { Check, ListOrdered, MoveVertical } from 'lucide-react';
import type { ReactNode } from 'react';
import { ServiceMark } from '@/features/services/ServiceMark';
import type { Language } from '@/i18n/i18n';
import { componentOf, type Template, templateOf } from './catalogue';
import { conditionMark, type Drop, Liquid, logoMark } from './Liquid';
import { texts } from './site';

interface SceneProps {
  language: Language;
}

/** The workflow that the page writes as a sentence, then runs. */
export const demoTemplate = templateOf('urgent-email');

/** Three drops across the scene, each at the middle of its column. */
const chain = [
  [240, 140, 130],
  [720, 140, 130],
  [1200, 140, 130],
] as const satisfies readonly Drop[];

/** The opening: a workflow written as one sentence, then the name and the promise of the product. */
export function SentenceScene({ language }: SceneProps) {
  const t = texts[language];
  const { start, condition, reaction } = t.home.sentence;
  return (
    <section className="site-opening site-frame flex flex-col justify-between gap-7 pt-4">
      <p className="site-sentence font-poster font-black [font-stretch:64%]">
        <span className="site-clause">
          <Words text={start.before} last={<WordDrop logo="gmail" tone="mandarine" />} />{' '}
          <Words text={start.after} />
        </span>{' '}
        <span className="site-clause">
          <Words text={condition} />
        </span>{' '}
        <span className="site-clause">
          <Words text={reaction.before} last={<WordDrop logo="discord" tone="litchi" />} />{' '}
          <Words text={reaction.after} />
        </span>
      </p>
      <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-5 lg:flex-nowrap">
        <div className="flex min-w-0 flex-col gap-x-6 gap-y-4 xl:grow xl:flex-row xl:items-end xl:justify-between">
          <div className="shrink-0">
            <Heading level={1} size="banner">
              {t.home.heading}
            </Heading>
          </div>
          <p className="max-w-[34rem] text-[1.1875rem] leading-normal">{t.home.intro}</p>
        </div>
        <span className="shrink-0">
          <Button href="/register" label={t.signUp} />
        </span>
      </div>
    </section>
  );
}

/** Words that light up one after the other. `last` stays on the line of the last one. */
function Words({ text, last }: { text: string; last?: ReactNode }) {
  const words = text.split(' ');
  return words.map((word, index) => {
    const isLast = index === words.length - 1;
    return (
      <span key={word}>
        {index > 0 && ' '}
        <span className="site-word">
          {word}
          {isLast && last}
        </span>
      </span>
    );
  });
}

const wordDrops = [
  [70, 70, 66],
  [168, 70, 38],
] as const satisfies readonly Drop[];

/** The logo of a service, set in the line as a drop that reaches for the next word. */
function WordDrop({ logo, tone }: { logo: 'gmail' | 'discord'; tone: 'mandarine' | 'litchi' }) {
  return (
    <Liquid
      drops={wordDrops}
      width={210}
      height={150}
      depth={9}
      className={`site-word-drop ${tone === 'mandarine' ? 'site-mandarine' : 'site-litchi'}`}
      marks={[logoMark(providerLogos[logo])]}
    />
  );
}

/** The same workflow running: what each step receives, and what it gives to the next one. */
export function RunScene({ language }: SceneProps) {
  const t = texts[language].home.demo;
  const sample: Record<string, string> = {
    'trigger.from': 'Léa <lea@example.com>',
    'trigger.subject': t.sampleSubject,
  };
  const word =
    demoTemplate.graph.nodes.find(({ condition }) => condition)?.condition?.compareTo ?? '';
  return (
    <section className="site-scene site-night site-run">
      <div className="site-frame flex flex-col gap-6">
        <div className="flex flex-wrap items-end justify-between gap-x-7 gap-y-4">
          <h2 className="site-title max-w-none">{t.title}</h2>
          <p className="type-body">
            {t.intro} <strong>{demoTemplate.name[language]}</strong>
          </p>
        </div>
        <div className="site-chain site-mandarine">
          <Liquid
            drops={chain}
            width={1440}
            height={300}
            depth={16}
            marks={[logoMark(providerLogos.gmail), conditionMark, logoMark(providerLogos.discord)]}
            hasSockets
          />
        </div>
        <ol className="grid gap-5 lg:grid-cols-3 lg:grid-rows-[auto_1fr] lg:gap-y-3">
          <Beat title={stepOf('trigger', language)}>
            <dl className="flex flex-col gap-1">
              <Field name={t.sender}>{sample['trigger.from']}</Field>
              <Field name={t.subject}>
                <Highlight text={t.sampleSubject} query={word} />
              </Field>
            </dl>
          </Beat>
          <Beat title={stepOf('condition', language)}>
            <p>
              <Highlight text={t.sampleSubject} query={word} />
            </p>
            <p className="flex items-center gap-2 font-semibold">
              <span className="grid size-[1.75rem] shrink-0 place-items-center rounded-full bg-pistache">
                <Icon icon={Check} size="sm" />
              </span>
              {t.yes}
            </p>
          </Beat>
          <Beat title={stepOf('announce', language)} isResult>
            <p className="site-result [overflow-wrap:anywhere]">
              <Message text={suggestionOf(demoTemplate, language)} values={sample} />
            </p>
            <p className="type-label">{t.sent}</p>
          </Beat>
        </ol>
        <p className="site-beat site-beat-last max-w-[60ch] type-body lg:max-w-none">{t.passes}</p>
      </div>
    </section>
  );
}

const stepOf = (node: string, language: Language) => demoTemplate.steps[node]?.[language] ?? '';

/** The message that a template proposes, with its references. */
const suggestionOf = ({ settings }: Template, language: Language) =>
  settings.find(({ param }) => param === 'message')?.suggestion?.[language] ?? '';

interface BeatProps {
  title: string;
  /** The last step: what the whole workflow is for. */
  isResult?: boolean;
  children: ReactNode;
}

/** One step of the run, under its drop. */
function Beat({ title, isResult, children }: BeatProps) {
  return (
    // The titles share a row: the cards are level, whatever the lines of each title.
    <li className="site-beat grid gap-3 lg:row-span-2 lg:grid-rows-subgrid">
      <h3 className="self-end type-title-3 text-balance">{title}</h3>
      <div
        className={`flex grow flex-col justify-between gap-3 rounded-card p-4 text-cassis ${isResult ? 'bg-litchi' : 'bg-orgeat'}`}
      >
        {children}
      </div>
    </li>
  );
}

function Field({ name, children }: { name: string; children: ReactNode }) {
  return (
    <div className="flex flex-wrap gap-x-2">
      <dt className="font-semibold">{name}</dt>
      <dd className="min-w-0 [overflow-wrap:anywhere]">{children}</dd>
    </div>
  );
}

/** A text whose references are replaced by the values of the run, which stay marked. */
function Message({ text, values }: { text: string; values: Record<string, string> }) {
  return text.split(/\{\{ ([\w.]+) \}\}/).map((part, index) =>
    // With a capture group, the references are the odd parts.
    index % 2 === 1 ? (
      <strong key={part} className="font-semibold">
        {values[part]}
      </strong>
    ) : (
      part
    ),
  );
}

/** An event and the three reactions that follow it, as the editor draws them. */
const built = [
  componentOf('github', 'new_release'),
  componentOf('discord', 'send_message'),
  componentOf('google', 'send_email'),
  componentOf('google', 'append_row'),
];

/** How a workflow is built. */
export function BuildScene({ language }: SceneProps) {
  const t = texts[language].home.how;
  return (
    <section className="site-scene site-curacao site-build">
      <div className="site-frame grid items-center gap-7 lg:grid-cols-[1.1fr_1fr] lg:gap-8">
        <div className="flex flex-col gap-6">
          <h2 className="site-title">{t.title}</h2>
          <ol className="flex flex-col gap-5">
            {t.steps.map(({ title, body }) => (
              <li key={title} className="max-w-[34rem]">
                <h3 className="poster-section">{title}</h3>
                <p className="mt-2 type-body">{body}</p>
              </li>
            ))}
          </ol>
        </div>
        <figure className="site-loop mx-auto w-full max-w-[clamp(30rem,55svh,38rem)]">
          <ol className="isolate flex flex-col text-cassis [--area-s1:var(--area-orgeat)]">
            {built.map(({ service, component }, index) => (
              <li key={component.id} className="site-built relative" data-step={index}>
                {index > 0 && (
                  <>
                    {/* The neck, then the same one once the run went through it. */}
                    <div className="site-joint relative">
                      <StepConnector isFromTrigger={index === 1} isShort />
                      <div className="site-flow absolute inset-0 z-[3]">
                        <StepConnector isDone isShort />
                      </div>
                    </div>
                    <span className="site-relay" />
                  </>
                )}
                <div className="site-step relative z-[1]">
                  <div
                    className={`site-card flex min-h-[clamp(5.5rem,10.5svh,7.5rem)] items-center gap-4 rounded-[2.125rem] px-[1.375rem] py-3 ${index === 0 ? 'bg-mandarine' : 'bg-orgeat'}`}
                  >
                    {/* On a light card, a light drop would not be seen. */}
                    <span
                      className={`site-built-mark inline-flex ${index > 0 ? '[&>span]:[--tone-side:var(--area-litchi-cote)] [&>span]:[--tone:var(--area-litchi)]' : ''}`}
                    >
                      <ServiceMark serviceId={service.id} name={service.name[language]} />
                    </span>
                    <span className="min-w-0 grow">
                      <span className="block text-[1.125rem] leading-snug font-bold">
                        {component.description[language]}
                      </span>
                      <span className="type-label">{service.name[language]}</span>
                    </span>
                    <span className="site-tick grid size-[1.75rem] shrink-0 place-items-center rounded-full bg-pistache">
                      <Icon icon={Check} size="sm" />
                    </span>
                  </div>
                </div>
              </li>
            ))}
          </ol>
          <figcaption className="mt-4 text-center type-label">{t.example}</figcaption>
          {/* What moves for long can be stopped (WCAG 2.2.2), without a script. Not ticked again by the browser
              when the visitor comes back: the loop would be paused on its first image, which is almost empty. */}
          <label className="site-pause mx-auto min-h-target w-fit cursor-pointer items-center gap-2 type-label">
            <input type="checkbox" autoComplete="off" className="size-[1.25rem] accent-cassis" />
            {t.pause}
          </label>
        </figure>
      </div>
    </section>
  );
}

/** A night of the example, newest first as in the product: when, which template, how it ended. */
const night = [
  { time: '06:38', template: templateOf('email-to-answer'), state: 'succeeded' },
  { time: '04:50', template: templateOf('book-the-hour'), state: 'failed' },
  { time: '03:12', template: demoTemplate, state: 'succeeded' },
  { time: '01:24', template: templateOf('tell-everyone'), state: 'succeeded' },
] as const;

/** Workflows run on the server, and say what they did. */
export function NightScene({ language }: SceneProps) {
  const t = texts[language].home.runs;
  return (
    <section className="site-scene site-pistache">
      <div className="site-frame flex flex-col gap-7">
        <h2 className="site-title site-title-wide">{t.title}</h2>
        <div className="grid items-start gap-7 lg:grid-cols-[1fr_1.5fr] lg:gap-8">
          <div className="flex max-w-[34rem] flex-col items-start gap-4 text-[1.1875rem] leading-normal">
            <p>{t.server}</p>
            <p>{t.history}</p>
            <p>{t.android}</p>
            <div className="mt-2">
              <Button href="/download/area.apk" variant="cassis" label={t.get} />
            </div>
          </div>
          <figure
            data-theme="light"
            className="site-runs min-w-0 text-cassis [--area-s1:var(--area-orgeat)]"
          >
            <RunList label={t.list}>
              {night.map(({ time, template, state }) => (
                <RunRow
                  key={time}
                  time={time}
                  title={template.name[language]}
                  subtitle={
                    state === 'failed' ? t.reason : (template.steps.trigger?.[language] ?? '')
                  }
                  status={<StatusBadge {...runStatus[state]} label={t[state]} />}
                />
              ))}
            </RunList>
            <figcaption className="mt-3 pl-5 type-label">{t.list}</figcaption>
          </figure>
        </div>
      </div>
    </section>
  );
}

/**
 * Leaves the steps of the wheel for a plain scroll, or comes back to them. It stays at the bottom of the
 * screen over the scenes. `steps.ts` shows it where there are steps, and runs it.
 */
export function StepsSwitch({ language }: SceneProps) {
  const t = texts[language].home.scroll;
  return (
    <div className="site-steps">
      <button
        type="button"
        hidden
        data-steps-switch="steps"
        className="group inline-flex min-h-target cursor-pointer items-center gap-2 rounded-full bg-cassis px-5 text-orgeat ring-2 ring-orgeat type-label"
      >
        <span className="inline-flex items-center gap-2 group-data-[steps-switch=free]:hidden">
          <Icon icon={MoveVertical} size="sm" />
          {t.free}
        </span>
        <span className="inline-flex items-center gap-2 group-data-[steps-switch=steps]:hidden">
          <Icon icon={ListOrdered} size="sm" />
          {t.steps}
        </span>
      </button>
    </div>
  );
}

const pair = [
  [170, 160, 150],
  [630, 160, 150],
] as const satisfies readonly Drop[];

/** The last word: one drop that reaches for another. */
export function LinkScene({ language }: SceneProps) {
  const t = texts[language];
  return (
    <section className="site-scene site-orange site-link">
      <div className="site-frame flex flex-col gap-7">
        <h2 className="site-title site-title-wide">{t.home.end.title}</h2>
        <div className="grid items-center gap-7 lg:grid-cols-2">
          <div className="flex flex-col items-start gap-5">
            <p className="max-w-[34rem] text-[1.1875rem] leading-normal font-medium">
              {t.home.end.text}
            </p>
            <Button href="/register" variant="cassis" label={t.signUp} />
          </div>
          <div className="site-pair site-orgeat">
            <Liquid
              drops={pair}
              width={800}
              height={340}
              depth={18}
              className="w-full"
              marks={[logoMark(providerLogos.github), logoMark(providerLogos.discord)]}
              hasSockets
            />
          </div>
        </div>
      </div>
    </section>
  );
}
