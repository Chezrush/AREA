import { MailButton, MailList, MailText, MailTitle } from '../components/blocks.tsx';
import { plural } from '../lang.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { rich } from '../text.tsx';

/** Welcome to the beta of the mobile app. */
export interface BetaInvitationProps extends BrandProps {
  testerCount: number;
  joinUrl: string;
  leaveUrl: string;
}

export default defineMail({
  id: 'betaInvitation',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      testerCount: 200,
      joinUrl: 'https://beta.area.example/join',
      leaveUrl: 'https://area.example/beta/leave',
    } satisfies BetaInvitationProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      testerCount: 200,
      joinUrl: 'https://beta.area.example/join',
      leaveUrl: 'https://area.example/beta/leave',
    } satisfies BetaInvitationProps,
  },
  content: (props: BetaInvitationProps, lang, text) => ({
    subject: text.subject,
    preview: text.preview,
    tone: 'done',
    icon: 'flask',
    footer: { kind: 'beta', leaveUrl: props.leaveUrl },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>
          {rich(plural(lang, props.testerCount, text.lead), { count: props.testerCount })}
        </MailText>
        <MailList
          items={[
            { icon: 'phone', text: text.ios },
            { icon: 'phone', text: text.android },
            { icon: 'message', text: text.feedback },
          ]}
        />
        <MailButton href={props.joinUrl} icon="download">
          {text.button}
        </MailButton>
        <MailText>{text.warning}</MailText>
      </>
    ),
  }),
});
