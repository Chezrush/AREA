import { MailList, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';

/** Someone was removed from a team. */
export interface RemovedFromTeamProps extends BrandProps {
  actor: string;
  team: string;
  when: string;
}

export default defineMail({
  id: 'removedFromTeam',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      actor: 'Hugo Bernard',
      team: 'Studio Léa',
      when: '21 December at 09:41',
    } satisfies RemovedFromTeamProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      actor: 'Hugo Bernard',
      team: 'Studio Léa',
      when: '21 décembre à 09:41',
    } satisfies RemovedFromTeamProps,
  },
  content: (props: RemovedFromTeamProps, _lang, text) => {
    const { actor, team, when } = props;
    return {
      subject: fill(text.subject, { team }),
      preview: fill(text.preview, { actor }),
      tone: 'info',
      icon: 'userMinus',
      footer: { kind: 'team' },
      body: (
        <>
          <MailTitle>{fill(text.title, { team })}</MailTitle>
          <MailText lead>{rich(text.lead, { actor, team, when })}</MailText>
          <MailList
            items={[
              { icon: 'layers', text: text.stay },
              { icon: 'user', text: text.personal },
            ]}
          />
          <MailText>{fill(text.question, { actor })}</MailText>
        </>
      ),
    };
  },
});
