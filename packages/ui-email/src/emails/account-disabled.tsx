import { MailButton, MailDataBox, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';

/** The team disabled an account. */
export interface AccountDisabledProps extends BrandProps {
  when: string;
  /** Written by the support agent. */
  reason: string;
  ticket: string;
  replyUrl: string;
}

export default defineMail({
  id: 'accountDisabled',
  sender: 'support',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      when: '21 December at 09:41',
      reason: 'Mass messages to Discord, against the terms of use (article 6.2)',
      ticket: 'SUP-2331',
      replyUrl: 'mailto:support@area.example',
    } satisfies AccountDisabledProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      when: '21 décembre à 09:41',
      reason: 'Envois massifs vers Discord, contraires aux conditions d’utilisation (article 6.2)',
      ticket: 'SUP-2331',
      replyUrl: 'mailto:support@area.example',
    } satisfies AccountDisabledProps,
  },
  content: (props: AccountDisabledProps, _lang, text) => ({
    subject: text.subject,
    preview: text.preview,
    tone: 'alert',
    icon: 'ban',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{fill(text.lead, { when: props.when })}</MailText>
        <MailDataBox
          rows={[
            { label: text.reason, value: props.reason },
            { label: text.ticket, value: props.ticket },
          ]}
        />
        <MailText>{text.appeal}</MailText>
        <MailButton href={props.replyUrl} icon="message" variant="ghost">
          {text.button}
        </MailButton>
      </>
    ),
  }),
});
