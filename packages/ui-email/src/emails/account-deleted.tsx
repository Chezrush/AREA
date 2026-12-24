import { MailDataBox, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';

/** The last email of a deleted account. */
export interface AccountDeletedProps extends BrandProps {
  /** Day and time of the erasure. */
  when: string;
  deleted: string;
  /** What the law makes the service keep. */
  kept: string;
  reference: string;
}

export default defineMail({
  id: 'accountDeleted',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      when: '20 January at 03:00',
      deleted: '4 AREA, 2,418 runs, 5 connections, settings',
      kept: 'The December invoice, as the law requires',
      reference: 'DEL-7Q2K',
    } satisfies AccountDeletedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      when: '20 janvier à 03:00',
      deleted: '4 AREA, 2 418 exécutions, 5 connexions, réglages',
      kept: 'La facture de décembre, par obligation légale',
      reference: 'DEL-7Q2K',
    } satisfies AccountDeletedProps,
  },
  content: (props: AccountDeletedProps, _lang, text) => ({
    subject: text.subject,
    preview: text.preview,
    tone: 'info',
    icon: 'checkCircle',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{fill(text.lead, { when: props.when })}</MailText>
        <MailDataBox
          rows={[
            { label: text.deleted, value: props.deleted },
            { label: text.kept, value: props.kept },
            { label: text.reference, value: props.reference },
          ]}
        />
        <MailText>{text.again}</MailText>
      </>
    ),
  }),
});
