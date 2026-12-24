import { MailButton, MailList, MailText, MailTitle } from '../components/blocks.tsx';
import { locales } from '../locales/index.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';

/** A role in a team changed. */
export interface RoleChangedProps extends BrandProps {
  actor: string;
  team: string;
  role: 'admin' | 'member';
  teamUrl: string;
}

export default defineMail({
  id: 'roleChanged',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      actor: 'Léa Martin',
      team: 'Studio Léa',
      role: 'admin',
      teamUrl: 'https://area.example/team',
    } satisfies RoleChangedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      actor: 'Léa Martin',
      team: 'Studio Léa',
      role: 'admin',
      teamUrl: 'https://area.example/team',
    } satisfies RoleChangedProps,
  },
  content: (props: RoleChangedProps, lang, text) => {
    const { actor, team } = props;
    const role = locales[lang].common.roles[props.role];
    return {
      subject: fill(text.subject, { role, team }),
      preview: fill(text.preview, { actor }),
      tone: 'info',
      icon: 'shieldCheck',
      footer: { kind: 'team' },
      body: (
        <>
          <MailTitle>{text.title}</MailTitle>
          <MailText lead>{rich(text.lead, { actor, role, team })}</MailText>
          <MailList
            items={
              props.role === 'admin'
                ? [
                    { icon: 'users', text: text.manageMembers },
                    { icon: 'plug', text: text.manageConnections },
                    { icon: 'shieldCheck', text: text.manageRoles },
                  ]
                : [
                    { icon: 'check', text: text.edit },
                    { icon: 'check', text: text.use },
                  ]
            }
          />
          <MailButton href={props.teamUrl} icon="arrowRight">
            {fill(text.button, { team })}
          </MailButton>
        </>
      ),
    };
  },
});
