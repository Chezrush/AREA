import { MailButton, MailDataBox, MailText, MailTitle } from '../components/blocks.tsx';
import { sentenceStart } from '../lang.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';
import { amount } from '../units.ts';

/** An incident is over. */
export interface IncidentResolvedProps extends BrandProps {
  day: string;
  from: string;
  to: string;
  delayMinutes: number;
  affected: readonly string[];
  cause: string;
  /** What was done so that it does not happen again. */
  remedy: string;
  reportUrl: string;
  statusUrl: string;
}

export default defineMail({
  id: 'incidentResolved',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      day: 'Monday 21 December',
      from: '14:05',
      to: '14:52',
      delayMinutes: 12,
      affected: ['Live Twitch', 'Issue triage'],
      cause: 'A processing queue filled up after an update',
      remedy: 'We added an alert that warns us before the queue overflows.',
      reportUrl: 'https://status.area.example/incidents/4',
      statusUrl: 'https://status.area.example',
    } satisfies IncidentResolvedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      day: 'lundi 21 décembre',
      from: '14:05',
      to: '14:52',
      delayMinutes: 12,
      affected: ['Live Twitch', 'Tri des issues'],
      cause: 'Une file de traitement saturée après une mise à jour',
      remedy: 'On a ajouté une alerte qui nous prévient avant que la file déborde.',
      reportUrl: 'https://status.area.example/incidents/4',
      statusUrl: 'https://status.area.example',
    } satisfies IncidentResolvedProps,
  },
  content: (props: IncidentResolvedProps, lang, text) => {
    const { day, from, to } = props;
    return {
      subject: text.subject,
      preview: fill(text.preview, { from, to }),
      tone: 'info',
      icon: 'siren',
      footer: { kind: 'service', statusUrl: props.statusUrl },
      body: (
        <>
          <MailTitle>{text.title}</MailTitle>
          <MailText lead>
            {fill(text.lead, {
              day: sentenceStart(lang, day),
              from,
              to,
              duration: amount(lang, 'minutes', props.delayMinutes),
            })}
          </MailText>
          <MailDataBox
            rows={[
              { label: text.affected, value: props.affected.join(', ') },
              { label: text.lost, value: text.nothing },
              { label: text.cause, value: props.cause },
            ]}
          />
          <MailText>{fill(text.sorry, { remedy: props.remedy })}</MailText>
          <MailButton href={props.reportUrl} icon="file" variant="ghost">
            {text.button}
          </MailButton>
        </>
      ),
    };
  },
});
