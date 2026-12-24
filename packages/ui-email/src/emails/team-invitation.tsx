import { MailButton, MailList, MailQuote, MailText, MailTitle } from '../components/blocks.tsx';
import { list } from '../lang.ts';
import { locales } from '../locales/index.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';
import { amount } from '../units.ts';

/** Invitation to join a team. */
export interface TeamInvitationProps extends BrandProps {
  inviter: string;
  team: string;
  role: 'admin' | 'member';
  /** Personal note of the inviter, shown as written. */
  message?: string;
  /** Services the team is connected to. */
  connections: readonly string[];
  validDays: number;
  validUntil: string;
  /** The only address the invitation works with. */
  email: string;
  invitationUrl: string;
}

export default defineMail({
  id: 'teamInvitation',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      inviter: 'Hugo Bernard',
      team: 'Studio Léa',
      role: 'member',
      message: 'We are automating the stream announcements, come and see!',
      connections: ['GitHub', 'Discord', 'Twitch', 'Gmail'],
      validDays: 7,
      validUntil: '28 December',
      email: 'marc@studio-lea.example',
      invitationUrl: 'https://area.example/invitations/3',
    } satisfies TeamInvitationProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      inviter: 'Hugo Bernard',
      team: 'Studio Léa',
      role: 'member',
      message: 'On automatise les annonces de live, viens voir !',
      connections: ['GitHub', 'Discord', 'Twitch', 'Gmail'],
      validDays: 7,
      validUntil: '28 décembre',
      email: 'marc@studio-lea.example',
      invitationUrl: 'https://area.example/invitations/3',
    } satisfies TeamInvitationProps,
  },
  content: (props: TeamInvitationProps, lang, text) => {
    const { inviter, team, message, connections } = props;
    const role = locales[lang].common.roles[props.role];
    return {
      subject: fill(text.subject, { inviter, team }),
      preview: text.preview,
      tone: 'action',
      icon: 'userPlus',
      footer: { kind: 'team' },
      body: (
        <>
          <MailTitle>{fill(text.title, { team })}</MailTitle>
          <MailText lead>{rich(text.lead, { inviter, team, role })}</MailText>
          {!message?.trim() ? null : <MailQuote>{fill(text.quote, { message })}</MailQuote>}
          <MailList
            items={[
              ...(props.role === 'admin'
                ? [{ icon: 'users' as const, text: text.manageMembers }]
                : []),
              { icon: 'check', text: text.edit },
              { icon: 'check', text: fill(text.use, { connections: list(lang, connections) }) },
              { icon: 'lock', text: text.private },
            ]}
          />
          <MailButton href={props.invitationUrl} icon="arrowRight">
            {text.button}
          </MailButton>
          <MailText>
            {fill(text.validity, {
              duration: amount(lang, 'days', props.validDays),
              date: props.validUntil,
              email: props.email,
            })}
          </MailText>
        </>
      ),
    };
  },
});
