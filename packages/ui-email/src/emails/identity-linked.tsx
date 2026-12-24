import { MailDataBox, MailNote, MailText, MailTitle } from '../components/blocks.tsx';
import { locales } from '../locales/index.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';

/** An external identity was linked to the account. */
export interface IdentityLinkedProps extends BrandProps {
  provider: string;
  email: string;
  when: string;
  device: string;
  unlinkUrl: string;
}

export default defineMail({
  id: 'identityLinked',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      provider: 'Google',
      email: 'lea@mail.example',
      when: 'Monday 21 December, 09:41',
      device: 'Chrome 131 on macOS',
      unlinkUrl: 'https://area.example/security/unlink',
    } satisfies IdentityLinkedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      provider: 'Google',
      email: 'lea@mail.example',
      when: 'Lundi 21 décembre, 09:41',
      device: 'Chrome 131 sur macOS',
      unlinkUrl: 'https://area.example/securite/retirer',
    } satisfies IdentityLinkedProps,
  },
  content: (props: IdentityLinkedProps, lang, text) => ({
    subject: fill(text.subject, { provider: props.provider }),
    preview: fill(text.preview, { provider: props.provider }),
    tone: 'done',
    icon: 'link',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{fill(text.title, { provider: props.provider })}</MailTitle>
        <MailText lead>
          {rich(text.lead, { provider: props.provider, email: props.email })}
        </MailText>
        <MailDataBox
          rows={[
            { label: locales[lang].common.when, value: props.when },
            { label: locales[lang].common.device, value: props.device },
          ]}
        />
        <MailNote icon="shieldAlert">{rich(text.note, {}, props.unlinkUrl)}</MailNote>
      </>
    ),
  }),
});
