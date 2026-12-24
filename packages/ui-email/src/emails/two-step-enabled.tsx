import { MailDataBox, MailNote, MailText, MailTitle } from '../components/blocks.tsx';
import { locales } from '../locales/index.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';

/** The second sign-in step was turned on. */
export interface TwoStepEnabledProps extends BrandProps {
  backupCodeCount: number;
  when: string;
}

export default defineMail({
  id: 'twoStepEnabled',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      backupCodeCount: 10,
      when: 'Monday 21 December, 09:41',
    } satisfies TwoStepEnabledProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      backupCodeCount: 10,
      when: 'Lundi 21 décembre, 09:41',
    } satisfies TwoStepEnabledProps,
  },
  content: (props: TwoStepEnabledProps, lang, text) => ({
    subject: text.subject,
    preview: text.preview,
    tone: 'done',
    icon: 'shieldCheck',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{text.lead}</MailText>
        <MailDataBox
          rows={[
            { label: text.method, value: text.app },
            { label: text.backupCodes, value: fill(text.keep, { count: props.backupCodeCount }) },
            { label: locales[lang].common.when, value: props.when },
          ]}
        />
        <MailNote icon="lifeBuoy">{text.note}</MailNote>
      </>
    ),
  }),
});
