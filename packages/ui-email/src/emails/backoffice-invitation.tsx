import { MailButton, MailList, MailText, MailTitle } from '../components/blocks.tsx';
import { locales } from '../locales/index.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';
import { amount } from '../units.ts';

/** Invitation to the back office, for the support role. */
export interface BackofficeInvitationProps extends BrandProps {
  inviter: string;
  activationUrl: string;
  linkHours: number;
}

export default defineMail({
  id: 'backofficeInvitation',
  sender: 'backoffice',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      inviter: 'Camille Roux',
      activationUrl: 'https://admin.area.example/invitations/5',
      linkHours: 48,
    } satisfies BackofficeInvitationProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      inviter: 'Camille Roux',
      activationUrl: 'https://admin.area.example/invitations/5',
      linkHours: 48,
    } satisfies BackofficeInvitationProps,
  },
  content: (props: BackofficeInvitationProps, lang, text) => {
    const { inviter } = props;
    const role = locales[lang].common.roles.support;
    return {
      subject: fill(text.subject, { inviter }),
      preview: fill(text.preview, { role }),
      tone: 'action',
      icon: 'shieldCheck',
      footer: { kind: 'backoffice' },
      body: (
        <>
          <MailTitle>{text.title}</MailTitle>
          <MailText lead>{rich(text.lead, { inviter, role })}</MailText>
          <MailList
            items={[
              { icon: 'users', text: text.users },
              { icon: 'eye', text: text.readOnly },
              { icon: 'lock', text: text.limits },
            ]}
          />
          <MailButton href={props.activationUrl} icon="key">
            {text.button}
          </MailButton>
          <MailText>
            {fill(text.steps, { duration: amount(lang, 'hours', props.linkHours) })}
          </MailText>
        </>
      ),
    };
  },
});
