import { MailButton, MailDataBox, MailNote, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail, type SessionFacts } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { sessionRows } from '../session.ts';
import { rich } from '../text.tsx';

/** The second sign-in step was turned off. */
export interface TwoStepDisabledProps extends BrandProps {
  session: SessionFacts;
  enableUrl: string;
  secureUrl: string;
}

export default defineMail({
  id: 'twoStepDisabled',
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
      enableUrl: 'https://area.example/security/two-step',
      secureUrl: 'https://area.example/security',
    } satisfies TwoStepDisabledProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      session: {
        when: 'Lundi 21 décembre, 09:41 (heure de Paris)',
        device: 'Chrome 131 sur macOS',
        ip: '203.0.113.37',
        place: 'Lyon, France',
      },
      enableUrl: 'https://area.example/securite/seconde-etape',
      secureUrl: 'https://area.example/securite',
    } satisfies TwoStepDisabledProps,
  },
  content: (props: TwoStepDisabledProps, lang, text) => ({
    subject: text.subject,
    preview: text.preview,
    tone: 'alert',
    icon: 'shieldOff',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{text.lead}</MailText>
        <MailDataBox rows={sessionRows(lang, props.session)} />
        <MailButton href={props.enableUrl} icon="shieldCheck" variant="ghost">
          {text.button}
        </MailButton>
        <MailNote icon="shieldAlert">{rich(text.note, {}, props.secureUrl)}</MailNote>
      </>
    ),
  }),
});
