import { MailList, MailText, MailTitle } from '../components/blocks.tsx';
import { plural } from '../lang.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';

/** A team was deleted. */
export interface TeamDeletedProps extends BrandProps {
  owner: string;
  team: string;
  areaCount: number;
  /** When the AREA were stopped. */
  stoppedAt: string;
  /** Day the data is erased. */
  date: string;
}

export default defineMail({
  id: 'teamDeleted',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      owner: 'Léa Martin',
      team: 'Studio Léa',
      areaCount: 14,
      stoppedAt: '09:41',
      date: '20 January',
    } satisfies TeamDeletedProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      owner: 'Léa Martin',
      team: 'Studio Léa',
      areaCount: 14,
      stoppedAt: '09:41',
      date: '20 janvier',
    } satisfies TeamDeletedProps,
  },
  content: (props: TeamDeletedProps, lang, text) => {
    const { owner, team, areaCount: count, date } = props;
    return {
      subject: fill(text.subject, { team, date }),
      preview: fill(plural(lang, count, text.preview), { count }),
      tone: 'alert',
      icon: 'trash',
      footer: { kind: 'team' },
      body: (
        <>
          <MailTitle>{fill(text.title, { team })}</MailTitle>
          <MailText lead>
            {rich(plural(lang, count, text.lead), { owner, team, count, time: props.stoppedAt })}
          </MailText>
          <MailList
            items={[
              { icon: 'calendar', text: fill(text.erased, { date }) },
              { icon: 'user', text: text.personal },
            ]}
          />
          <MailText>{fill(text.undo, { owner })}</MailText>
        </>
      ),
    };
  },
});
