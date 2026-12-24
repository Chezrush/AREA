import { MailButton, MailText, MailTitle } from '../components/blocks.tsx';
import { plural } from '../lang.ts';
import { locales } from '../locales/index.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';

/** Someone accepted an invitation. */
export interface InvitationAcceptedProps extends BrandProps {
  firstName: string;
  name: string;
  email: string;
  team: string;
  role: 'admin' | 'member';
  joinedAt: string;
  memberCount: number;
  membersUrl: string;
}

export default defineMail({
  id: 'invitationAccepted',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      firstName: 'Marc',
      name: 'Marc Durand',
      email: 'marc@studio-lea.example',
      team: 'Studio Léa',
      role: 'member',
      joinedAt: '09:41',
      memberCount: 9,
      membersUrl: 'https://area.example/team/members',
    } satisfies InvitationAcceptedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      firstName: 'Marc',
      name: 'Marc Durand',
      email: 'marc@studio-lea.example',
      team: 'Studio Léa',
      role: 'member',
      joinedAt: '09:41',
      memberCount: 9,
      membersUrl: 'https://area.example/team/members',
    } satisfies InvitationAcceptedProps,
  },
  content: (props: InvitationAcceptedProps, lang, text) => {
    const { firstName, name, email, team, memberCount: count } = props;
    const role = locales[lang].common.roles[props.role];
    return {
      subject: fill(text.subject, { firstName, team }),
      preview: fill(text.preview, { role, time: props.joinedAt }),
      tone: 'done',
      icon: 'userCheck',
      footer: { kind: 'team' },
      body: (
        <>
          <MailTitle>{fill(text.title, { firstName })}</MailTitle>
          <MailText lead>{rich(text.lead, { name, email, team, role })}</MailText>
          <MailButton href={props.membersUrl} icon="users" variant="ghost">
            {text.button}
          </MailButton>
          <MailText>{fill(plural(lang, count, text.count), { team, count })}</MailText>
        </>
      ),
    };
  },
});
