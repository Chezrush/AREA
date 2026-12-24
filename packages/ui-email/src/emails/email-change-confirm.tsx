import { MailButton, MailFallbackLink, MailText, MailTitle } from '../components/blocks.tsx';
import { locales } from '../locales/index.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';
import { amount } from '../units.ts';

/** Sent to the new address, to confirm it. */
export interface EmailChangeConfirmProps extends BrandProps {
  oldEmail: string;
  newEmail: string;
  confirmUrl: string;
  linkHours: number;
}

export default defineMail({
  id: 'emailChangeConfirm',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      oldEmail: 'lea@mail.example',
      newEmail: 'lea.martin@mail.example',
      confirmUrl: 'https://area.example/address/c71d-02b9',
      linkHours: 24,
    } satisfies EmailChangeConfirmProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      oldEmail: 'lea@mail.example',
      newEmail: 'lea.martin@mail.example',
      confirmUrl: 'https://area.example/adresse/c71d-02b9',
      linkHours: 24,
    } satisfies EmailChangeConfirmProps,
  },
  content: (props: EmailChangeConfirmProps, lang, text) => ({
    subject: text.subject,
    preview: fill(text.preview, { newEmail: props.newEmail }),
    tone: 'action',
    icon: 'at',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{rich(text.lead, { newEmail: props.newEmail })}</MailText>
        <MailButton href={props.confirmUrl} icon="arrowRight">
          {text.button}
        </MailButton>
        <MailFallbackLink href={props.confirmUrl} label={locales[lang].common.fallback} />
        <MailText>
          {fill(text.until, {
            oldEmail: props.oldEmail,
            duration: amount(lang, 'hours', props.linkHours),
          })}
        </MailText>
      </>
    ),
  }),
});
