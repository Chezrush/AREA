import { MailButton, MailDataBox, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail, type SessionFacts } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { sessionRows } from '../session.ts';
import { fill, rich } from '../text.tsx';

/** Sent to the old address while a change is pending. */
export interface EmailChangeWarningProps extends BrandProps {
  oldEmail: string;
  newEmail: string;
  session: SessionFacts;
  cancelUrl: string;
}

export default defineMail({
  id: 'emailChangeWarning',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      oldEmail: 'lea@mail.example',
      newEmail: 'lea.martin@mail.example',
      session: {
        when: 'Monday 21 December, 09:41 (Paris time)',
        device: 'Chrome 131 on macOS',
        ip: '203.0.113.37',
        place: 'Lyon, France',
      },
      cancelUrl: 'https://area.example/security/cancel',
    } satisfies EmailChangeWarningProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      oldEmail: 'lea@mail.example',
      newEmail: 'lea.martin@mail.example',
      session: {
        when: 'Lundi 21 décembre, 09:41 (heure de Paris)',
        device: 'Chrome 131 sur macOS',
        ip: '203.0.113.37',
        place: 'Lyon, France',
      },
      cancelUrl: 'https://area.example/securite/annuler',
    } satisfies EmailChangeWarningProps,
  },
  content: (props: EmailChangeWarningProps, lang, text) => ({
    subject: text.subject,
    preview: fill(text.preview, { newEmail: props.newEmail }),
    tone: 'alert',
    icon: 'at',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>
          {rich(text.lead, { oldEmail: props.oldEmail, newEmail: props.newEmail })}
        </MailText>
        <MailDataBox rows={sessionRows(lang, props.session)} />
        <MailText>{text.advice}</MailText>
        <MailButton href={props.cancelUrl} icon="shieldAlert" variant="alert">
          {text.button}
        </MailButton>
      </>
    ),
  }),
});
