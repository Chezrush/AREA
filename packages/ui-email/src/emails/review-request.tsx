import { MailButton, MailQuote, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';
import { amount } from '../units.ts';

/** A message waits for an approval before it is sent. */
export interface ReviewRequestProps extends BrandProps {
  area: string;
  destination: string;
  /** The message to approve, shown as written. */
  message: string;
  expiresHours: number;
  reviewUrl: string;
  preferencesUrl: string;
  /** One sentence for the inbox preview, instead of the general one. */
  highlight?: string;
}

export default defineMail({
  id: 'reviewRequest',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      area: 'Release announcement',
      destination: 'Discord, #announcements',
      message:
        'v2.4.0 is out: new builder, AREA export, 18 fixes. Notes: code.example/studio-lea/releases',
      expiresHours: 3,
      reviewUrl: 'https://area.example/reviews/9',
      preferencesUrl: 'https://area.example/settings/emails',
      highlight: 'Expires in 3 h: “Release v2.4.0” to Discord.',
    } satisfies ReviewRequestProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      area: 'Publication d’une release',
      destination: 'Discord, #annonces',
      message:
        'La v2.4.0 est sortie : nouveau builder, export des AREA, 18 corrections. Notes : code.example/studio-lea/releases',
      expiresHours: 3,
      reviewUrl: 'https://area.example/relectures/9',
      preferencesUrl: 'https://area.example/reglages/e-mails',
      highlight: 'Expire dans 3 h : « Release v2.4.0 » vers Discord.',
    } satisfies ReviewRequestProps,
  },
  content: (props: ReviewRequestProps, lang, text) => {
    const { area, destination, expiresHours: hours } = props;
    return {
      subject: text.subject,
      preview: props.highlight ?? fill(text.preview, { hours, area, destination }),
      tone: 'action',
      icon: 'hourglass',
      footer: { kind: 'area', preferencesUrl: props.preferencesUrl },
      body: (
        <>
          <MailTitle>{text.title}</MailTitle>
          <MailText lead>{rich(text.lead, { area, destination })}</MailText>
          <MailQuote>{props.message}</MailQuote>
          <MailButton href={props.reviewUrl} icon="arrowRight">
            {text.button}
          </MailButton>
          <MailText>{fill(text.timeout, { duration: amount(lang, 'hours', hours) })}</MailText>
        </>
      ),
    };
  },
});
