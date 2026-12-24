import { MailButton, MailDataBox, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';

/** The team paused an AREA. */
export interface AutomationPausedProps extends BrandProps {
  area: string;
  when: string;
  reason: string;
  ticket: string;
  areaUrl: string;
  preferencesUrl: string;
  /** One sentence for the inbox preview, instead of the general one. */
  highlight?: string;
}

export default defineMail({
  id: 'automationPaused',
  sender: 'support',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      area: 'New subscribers',
      when: '21 December at 09:41',
      reason: 'Loop: the webhook was triggering itself, 400 messages a minute to Discord',
      ticket: 'SUP-2340',
      areaUrl: 'https://area.example/areas/7',
      preferencesUrl: 'https://area.example/settings/emails',
      highlight: '“New subscribers” was sending 400 messages a minute.',
    } satisfies AutomationPausedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      area: 'Nouveaux abonnés',
      when: '21 décembre à 09:41',
      reason: 'Boucle : le webhook se déclenchait lui-même, 400 messages par minute vers Discord',
      ticket: 'SUP-2340',
      areaUrl: 'https://area.example/areas/7',
      preferencesUrl: 'https://area.example/reglages/e-mails',
      highlight: '« Nouveaux abonnés » envoyait 400 messages par minute.',
    } satisfies AutomationPausedProps,
  },
  content: (props: AutomationPausedProps, _lang, text) => ({
    subject: text.subject,
    preview: props.highlight ?? fill(text.preview, { area: props.area, when: props.when }),
    tone: 'alert',
    icon: 'pause',
    footer: { kind: 'area', preferencesUrl: props.preferencesUrl },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{rich(text.lead, { area: props.area, when: props.when })}</MailText>
        <MailDataBox
          rows={[
            { label: text.reason, value: props.reason },
            { label: text.ticket, value: props.ticket },
            { label: text.kept, value: text.intact },
          ]}
        />
        <MailText>{text.fix}</MailText>
        <MailButton href={props.areaUrl} icon="arrowRight">
          {text.button}
        </MailButton>
      </>
    ),
  }),
});
