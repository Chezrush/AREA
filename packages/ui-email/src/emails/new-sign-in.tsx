import { MailButton, MailDataBox, MailNote, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail, type SessionFacts } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { sessionRows } from '../session.ts';
import { fill } from '../text.tsx';

/** An unknown device signed in. */
export interface NewSignInProps extends BrandProps {
  session: SessionFacts;
  /** Short name of the device for the subject, such as "Chrome on Mac". */
  deviceName: string;
  /** Day and time, short, for the inbox preview. */
  shortWhen: string;
  secureUrl: string;
}

export default defineMail({
  id: 'newSignIn',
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
      deviceName: 'Chrome on Mac',
      shortWhen: 'Monday 09:41',
      secureUrl: 'https://area.example/security',
    } satisfies NewSignInProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      session: {
        when: 'Lundi 21 décembre, 09:41 (heure de Paris)',
        device: 'Chrome 131 sur macOS',
        ip: '203.0.113.37',
        place: 'Lyon, France',
      },
      deviceName: 'Chrome sur Mac',
      shortWhen: 'lundi 09:41',
      secureUrl: 'https://area.example/securite',
    } satisfies NewSignInProps,
  },
  content: (props: NewSignInProps, lang, text) => ({
    subject: fill(text.subject, { device: props.deviceName }),
    preview: `${props.session.place} · ${props.session.ip} · ${props.shortWhen}`,
    tone: 'alert',
    icon: 'logIn',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{text.lead}</MailText>
        <MailDataBox rows={sessionRows(lang, props.session)} />
        <MailText>{text.ok}</MailText>
        <MailButton href={props.secureUrl} icon="shieldAlert" variant="alert">
          {text.button}
        </MailButton>
        <MailText>{text.effect}</MailText>
        <MailNote icon="mapPin">{text.note}</MailNote>
      </>
    ),
  }),
});
