import { MailDataBox, MailNote, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';
import { amount } from '../units.ts';

/** Summary of a support access. */
export interface SupportAccessClosedProps extends BrandProps {
  agent: string;
  closedAt: string;
  minutes: number;
  pageCount: number;
  /** The pages that were looked at. */
  viewed: string;
  /** What was changed; absent when nothing was. */
  changes?: string;
  request: string;
}

export default defineMail({
  id: 'supportAccessClosed',
  sender: 'support',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      agent: 'Nadia',
      closedAt: '10:12',
      minutes: 14,
      pageCount: 6,
      viewed: 'History, one run of Live Twitch, Services, Twitch',
      request: 'SUP-2318',
    } satisfies SupportAccessClosedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      agent: 'Nadia',
      closedAt: '10:12',
      minutes: 14,
      pageCount: 6,
      viewed: 'Historique, une exécution de Live Twitch, Services, Twitch',
      request: 'SUP-2318',
    } satisfies SupportAccessClosedProps,
  },
  content: (props: SupportAccessClosedProps, lang, text) => {
    const { agent, minutes, pageCount: pages } = props;
    const changes = props.changes === undefined ? text.unchanged : text.changed;
    return {
      subject: text.subject,
      preview: fill(text.preview, {
        duration: amount(lang, 'minutes', minutes),
        pages: amount(lang, 'pages', pages),
        changes,
      }),
      tone: 'info',
      icon: 'logOut',
      footer: { kind: 'security' },
      body: (
        <>
          <MailTitle>{text.title}</MailTitle>
          <MailText lead>{fill(text.lead, { agent, time: props.closedAt })}</MailText>
          <MailDataBox
            rows={[
              { label: text.duration, value: amount(lang, 'minutes', minutes) },
              { label: text.viewed, value: props.viewed },
              { label: text.modified, value: props.changes ?? text.nothing },
              { label: text.request, value: props.request },
            ]}
          />
          <MailText>{text.answer}</MailText>
          <MailNote icon="scroll">{text.note}</MailNote>
        </>
      ),
    };
  },
});
