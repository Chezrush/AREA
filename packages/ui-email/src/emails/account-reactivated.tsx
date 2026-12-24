import { MailButton, MailNote, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';

/** A disabled account is active again. */
export interface AccountReactivatedProps extends BrandProps {
  ticket: string;
  appUrl: string;
}

export default defineMail({
  id: 'accountReactivated',
  sender: 'support',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      ticket: 'SUP-2331',
      appUrl: 'https://area.example/areas',
    } satisfies AccountReactivatedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      ticket: 'SUP-2331',
      appUrl: 'https://area.example/areas',
    } satisfies AccountReactivatedProps,
  },
  content: (props: AccountReactivatedProps, _lang, text) => ({
    subject: text.subject,
    preview: text.preview,
    tone: 'done',
    icon: 'checkCircle',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{text.lead}</MailText>
        <MailButton href={props.appUrl} icon="arrowRight">
          {text.button}
        </MailButton>
        <MailNote icon="message">{fill(text.note, { ticket: props.ticket })}</MailNote>
      </>
    ),
  }),
});
