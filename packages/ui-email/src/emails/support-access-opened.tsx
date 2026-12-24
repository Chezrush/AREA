import { MailButton, MailDataBox, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';
import { amount } from '../units.ts';

/** A support agent opened the account. */
export interface SupportAccessOpenedProps extends BrandProps {
  agent: string;
  /** Written by the agent. */
  reason: string;
  request: string;
  minutes: number;
  until: string;
  endSessionUrl: string;
}

export default defineMail({
  id: 'supportAccessOpened',
  sender: 'support',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      agent: 'Nadia',
      reason:
        'No longer receives the Twitch streams: I am checking the connection and the last run.',
      request: 'SUP-2318',
      minutes: 30,
      until: '10:28',
      endSessionUrl: 'https://area.example/support-access/end',
    } satisfies SupportAccessOpenedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      agent: 'Nadia',
      reason: 'Ne reçoit plus les lives Twitch : je vérifie la connexion et la dernière exécution.',
      request: 'SUP-2318',
      minutes: 30,
      until: '10:28',
      endSessionUrl: 'https://area.example/acces-support/fermer',
    } satisfies SupportAccessOpenedProps,
  },
  content: (props: SupportAccessOpenedProps, lang, text) => {
    const { agent, request, minutes } = props;
    return {
      subject: text.subject,
      preview: fill(text.preview, { agent, request, duration: amount(lang, 'minutes', minutes) }),
      tone: 'alert',
      icon: 'eye',
      footer: { kind: 'security' },
      body: (
        <>
          <MailTitle>{text.title}</MailTitle>
          <MailText lead>{rich(text.lead, { agent })}</MailText>
          <MailDataBox
            rows={[
              { label: text.reason, value: props.reason },
              { label: text.request, value: request },
              { label: text.mode, value: text.readOnly },
              {
                label: text.duration,
                value: fill(text.until, {
                  duration: amount(lang, 'minutes', minutes),
                  until: props.until,
                }),
              },
              { label: text.never, value: text.secrets },
            ]}
          />
          <MailText>{text.summary}</MailText>
          <MailButton href={props.endSessionUrl} icon="shieldAlert" variant="alert">
            {text.button}
          </MailButton>
          <MailText>{text.effect}</MailText>
        </>
      ),
    };
  },
});
