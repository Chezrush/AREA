import {
  MailButton,
  MailDataBox,
  MailFallbackLink,
  MailNote,
  MailText,
  MailTitle,
} from '../components/blocks.tsx';
import { locales } from '../locales/index.ts';
import { type BrandProps, defineMail, type SessionFacts } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { sessionRows } from '../session.ts';
import { fill } from '../text.tsx';
import { amount } from '../units.ts';

/** Link to choose a new password. */
export interface PasswordResetProps extends BrandProps {
  resetUrl: string;
  linkHours: number;
  session: SessionFacts;
}

export default defineMail({
  id: 'passwordReset',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      resetUrl: 'https://area.example/password/1b7e-9c30',
      linkHours: 1,
      session: {
        when: 'Monday 21 December, 09:41 (Paris time)',
        device: 'Chrome 131 on macOS',
        ip: '203.0.113.37',
        place: 'Lyon, France',
      },
    } satisfies PasswordResetProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      resetUrl: 'https://area.example/mot-de-passe/1b7e-9c30',
      linkHours: 1,
      session: {
        when: 'Lundi 21 décembre, 09:41 (heure de Paris)',
        device: 'Chrome 131 sur macOS',
        ip: '203.0.113.37',
        place: 'Lyon, France',
      },
    } satisfies PasswordResetProps,
  },
  content: (props: PasswordResetProps, lang, text) => ({
    subject: text.subject,
    preview: fill(text.preview, { duration: amount(lang, 'hours', props.linkHours) }),
    tone: 'action',
    icon: 'key',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{text.lead}</MailText>
        <MailButton href={props.resetUrl} icon="arrowRight">
          {text.button}
        </MailButton>
        <MailFallbackLink href={props.resetUrl} label={locales[lang].common.fallback} />
        <MailDataBox rows={sessionRows(lang, props.session)} />
        <MailNote icon="info">
          {fill(text.note, { duration: amount(lang, 'hours', props.linkHours) })}
        </MailNote>
      </>
    ),
  }),
});
