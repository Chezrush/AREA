import { MailButton, MailList, MailText, MailTitle } from '../components/blocks.tsx';
import { plural } from '../lang.ts';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill } from '../text.tsx';
import { amount } from '../units.ts';

/** The deletion of an account was asked for. */
export interface DeletionScheduledProps extends BrandProps {
  /** Day the data is erased. */
  date: string;
  /** Days left to change one's mind. */
  days: number;
  connectionCount: number;
  /** A team the reader must hand over first. */
  team?: string;
  cancelUrl: string;
}

export default defineMail({
  id: 'deletionScheduled',
  sender: 'hello',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      date: '20 January',
      days: 30,
      connectionCount: 5,
      team: 'Studio Léa',
      cancelUrl: 'https://area.example/deletion/cancel',
    } satisfies DeletionScheduledProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      date: '20 janvier',
      days: 30,
      connectionCount: 5,
      team: 'Studio Léa',
      cancelUrl: 'https://area.example/suppression/annuler',
    } satisfies DeletionScheduledProps,
  },
  content: (props: DeletionScheduledProps, lang, text) => ({
    subject: fill(text.subject, { date: props.date }),
    preview: fill(text.preview, { duration: amount(lang, 'days', props.days) }),
    tone: 'alert',
    icon: 'trash',
    footer: { kind: 'security' },
    body: (
      <>
        <MailTitle>{fill(text.title, { date: props.date })}</MailTitle>
        <MailText lead>{text.lead}</MailText>
        <MailList
          items={[
            { icon: 'calendar', text: fill(text.erased, { date: props.date }) },
            ...(props.connectionCount === 0
              ? []
              : [
                  {
                    icon: 'unplug' as const,
                    text: fill(plural(lang, props.connectionCount, text.revoked), {
                      count: props.connectionCount,
                    }),
                  },
                ]),
            ...(props.team === undefined
              ? []
              : [{ icon: 'users' as const, text: fill(text.leave, { team: props.team }) }]),
          ]}
        />
        <MailButton href={props.cancelUrl} icon="undo" variant="ghost">
          {text.button}
        </MailButton>
        <MailText>{fill(text.signIn, { date: props.date })}</MailText>
      </>
    ),
  }),
});
