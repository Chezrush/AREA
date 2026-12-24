import { MailCode, MailDataBox, MailNote, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail, type SessionFacts } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { sessionRows } from '../session.ts';
import { fill, rich } from '../text.tsx';
import { amount } from '../units.ts';

/** The one-time code of a sign-in: the only email with a code in its subject. */
export interface LoginCodeProps extends BrandProps {
  code: string;
  minutes: number;
  session: SessionFacts;
}

export default defineMail({
  id: 'loginCode',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      code: '482 913',
      minutes: 10,
      session: {
        when: 'Monday 21 December, 09:41 (Paris time)',
        device: 'Chrome 131 on macOS',
        ip: '203.0.113.37',
        place: 'Lyon, France',
      },
    } satisfies LoginCodeProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      code: '482 913',
      minutes: 10,
      session: {
        when: 'Lundi 21 décembre, 09:41 (heure de Paris)',
        device: 'Chrome 131 sur macOS',
        ip: '203.0.113.37',
        place: 'Lyon, France',
      },
    } satisfies LoginCodeProps,
  },
  content: (props: LoginCodeProps, lang, text) => ({
    subject: fill(text.subject, { code: props.code }),
    preview: fill(text.preview, { duration: amount(lang, 'minutes', props.minutes) }),
    tone: 'info',
    icon: 'key',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{text.lead}</MailText>
        <MailCode code={props.code} />
        <MailText>
          {fill(text.validity, { duration: amount(lang, 'minutes', props.minutes) })}
        </MailText>
        <MailDataBox rows={sessionRows(lang, props.session)} />
        <MailNote icon="shieldAlert">{rich(text.note)}</MailNote>
      </>
    ),
  }),
});
