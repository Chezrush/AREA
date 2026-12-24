import { MailDataBox, MailNote, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail, type SessionFacts } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { sessionRows } from '../session.ts';
import { rich } from '../text.tsx';

/** The password of an account was changed. */
export interface PasswordChangedProps extends BrandProps {
  session: SessionFacts;
  secureUrl: string;
}

export default defineMail({
  id: 'passwordChanged',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      session: {
        when: 'Monday 21 December, 09:41 (Paris time)',
        device: 'Chrome 131 on macOS',
        ip: '203.0.113.37',
        place: 'Lyon, France',
      },
      secureUrl: 'https://area.example/security',
    } satisfies PasswordChangedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      session: {
        when: 'Lundi 21 décembre, 09:41 (heure de Paris)',
        device: 'Chrome 131 sur macOS',
        ip: '203.0.113.37',
        place: 'Lyon, France',
      },
      secureUrl: 'https://area.example/securite',
    } satisfies PasswordChangedProps,
  },
  content: (props: PasswordChangedProps, lang, text) => ({
    subject: text.subject,
    preview: text.preview,
    tone: 'done',
    icon: 'shieldCheck',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{text.lead}</MailText>
        <MailDataBox rows={sessionRows(lang, props.session)} />
        <MailNote icon="shieldAlert">{rich(text.note, {}, props.secureUrl)}</MailNote>
      </>
    ),
  }),
});
