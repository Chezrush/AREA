import {
  MailButton,
  MailFallbackLink,
  MailList,
  MailNote,
  MailText,
  MailTitle,
} from '../components/blocks.tsx';
import { locales } from '../locales/index.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';
import { amount } from '../units.ts';

/** Confirmation of the address of a new account. */
export interface WelcomeProps extends BrandProps {
  name: string;
  confirmUrl: string;
  /** How long the link works. */
  linkHours: number;
  /** After how long an unconfirmed account is deleted. */
  deletionDays: number;
}

export default defineMail({
  id: 'welcome',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      name: 'Léa',
      confirmUrl: 'https://area.example/confirm/8f2c-e41a',
      linkHours: 24,
      deletionDays: 7,
    } satisfies WelcomeProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      name: 'Léa',
      confirmUrl: 'https://area.example/confirmer/8f2c-e41a',
      linkHours: 24,
      deletionDays: 7,
    } satisfies WelcomeProps,
  },
  content: (props: WelcomeProps, lang, text) => ({
    subject: text.subject,
    preview: text.preview,
    tone: 'action',
    icon: 'mailCheck',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{fill(text.title, { name: props.name })}</MailTitle>
        <MailText lead>{text.lead}</MailText>
        <MailButton href={props.confirmUrl} icon="arrowRight">
          {text.button}
        </MailButton>
        <MailFallbackLink href={props.confirmUrl} label={locales[lang].common.fallback} />
        <MailText>
          {fill(text.validity, { duration: amount(lang, 'hours', props.linkHours) })}
        </MailText>
        <MailList
          items={[
            { icon: 'plug', text: text.connect },
            { icon: 'layers', text: text.create },
            { icon: 'phone', text: text.install },
          ]}
        />
        <MailNote icon="info">
          {fill(text.note, { duration: amount(lang, 'days', props.deletionDays) })}
        </MailNote>
      </>
    ),
  }),
});
