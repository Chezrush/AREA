import { MailButton, MailList, MailStats, MailText, MailTitle } from '../components/blocks.tsx';
import { number, plural } from '../lang.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';
import { amount } from '../units.ts';

/** The weekly summary. */
export interface WeeklySummaryProps extends BrandProps {
  /** First and last day of the week. */
  from: string;
  to: string;
  runs: number;
  /** Share of successful runs, between 0 and 1. */
  successRate: number;
  hoursSaved: number;
  secondsPerTask: number;
  /** One line per AREA or service worth a mention. */
  lines: readonly { status: 'ok' | 'failed' | 'reconnect'; text: string }[];
  /** One sentence for the inbox preview. */
  highlight: string;
  historyUrl: string;
  unsubscribeUrl: string;
  preferencesUrl: string;
}

const statusIcons = { ok: 'checkCircle', failed: 'alert', reconnect: 'unplug' } as const;

export default defineMail({
  id: 'weeklySummary',
  sender: 'summary',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      from: 'Monday 14',
      to: 'Sunday 20 December',
      runs: 312,
      successRate: 311 / 312,
      hoursSaved: 4.2,
      secondsPerTask: 50,
      lines: [
        { status: 'ok', text: 'Live Twitch · 18 stream announcements' },
        { status: 'ok', text: 'Issue triage · 41 issues sorted' },
        { status: 'failed', text: 'Release announcement · 1 failure, Gmail' },
        { status: 'reconnect', text: 'Twitch needs reconnecting' },
      ],
      highlight: 'Live Twitch ran 18 times. Release announcement failed once.',
      historyUrl: 'https://area.example/history',
      unsubscribeUrl: 'https://area.example/settings/emails/summary',
      preferencesUrl: 'https://area.example/settings/emails',
    } satisfies WeeklySummaryProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      from: 'lundi 14',
      to: 'dimanche 20 décembre',
      runs: 312,
      successRate: 311 / 312,
      hoursSaved: 4.2,
      secondsPerTask: 50,
      lines: [
        { status: 'ok', text: 'Live Twitch · 18 annonces de live' },
        { status: 'ok', text: 'Tri des issues · 41 issues classées' },
        { status: 'failed', text: 'Publication d’une release · 1 échec, Gmail' },
        { status: 'reconnect', text: 'Twitch est à reconnecter' },
      ],
      highlight: 'Live Twitch a tourné 18 fois. Publication d’une release a échoué une fois.',
      historyUrl: 'https://area.example/historique',
      unsubscribeUrl: 'https://area.example/reglages/e-mails/resume',
      preferencesUrl: 'https://area.example/reglages/e-mails',
    } satisfies WeeklySummaryProps,
  },
  content: (props: WeeklySummaryProps, lang, text) => ({
    subject: fill(text.subject, {
      runs: amount(lang, 'runs', props.runs),
      review: props.lines.filter((line) => line.status !== 'ok').length,
    }),
    preview: props.highlight,
    tone: 'info',
    icon: 'chart',
    footer: {
      kind: 'summary',
      unsubscribeUrl: props.unsubscribeUrl,
      preferencesUrl: props.preferencesUrl,
    },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{fill(text.period, { from: props.from, to: props.to })}</MailText>
        <MailStats
          items={[
            { value: number(lang, props.runs), label: plural(lang, props.runs, text.runs) },
            {
              // Rounded down: one failure must never read as 100%.
              value: number(lang, Math.floor(props.successRate * 100 + 1e-9) / 100, {
                style: 'percent',
              }),
              label: text.successful,
            },
            {
              value: `${number(lang, props.hoursSaved, { maximumFractionDigits: 1 })}\u00a0h`,
              label: fill(text.saved, { seconds: props.secondsPerTask }),
            },
          ]}
        />
        <MailList
          items={props.lines.map((line) => ({
            icon: statusIcons[line.status],
            word: text.status[line.status],
            text: line.text,
          }))}
        />
        <MailButton href={props.historyUrl} icon="arrowRight">
          {text.button}
        </MailButton>
      </>
    ),
  }),
});
