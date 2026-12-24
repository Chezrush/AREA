import { MailButton, MailList, MailText, MailTitle } from '../components/blocks.tsx';
import { type BrandProps, defineMail } from '../mail.tsx';
import { sampleAddress, sampleAssetsUrl } from '../samples.ts';
import { fill, rich } from '../text.tsx';

/** A new test version is available. */
export interface BetaVersionProps extends BrandProps {
  version: string;
  notes: readonly { kind: 'new' | 'fix'; text: string }[];
  /** What the testers should try first. */
  testFirst: string;
  feedbackUrl: string;
  leaveUrl: string;
  /** One sentence for the inbox preview, instead of the general one. */
  highlight?: string;
}

export default defineMail({
  id: 'betaVersion',
  sender: 'beta',
  samples: {
    en: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      version: '3.2.0 (412)',
      notes: [
        { kind: 'new', text: 'Resizable Android widgets, from 2×2 to 4×3' },
        { kind: 'new', text: 'The builder keeps your place when you leave the app' },
        { kind: 'fix', text: '9 fixes, including the crash on the way back from Twitch' },
      ],
      testFirst: 'the “My AREA” widget at 4×3',
      feedbackUrl: 'mailto:beta@area.example',
      leaveUrl: 'https://area.example/beta/leave',
      highlight: 'Resizable Android widgets and 9 fixes.',
    } satisfies BetaVersionProps,
    fr: {
      address: sampleAddress,
      assetsUrl: sampleAssetsUrl,
      version: '3.2.0 (412)',
      notes: [
        { kind: 'new', text: 'Widgets Android redimensionnables, de 2×2 à 4×3' },
        { kind: 'new', text: 'Le builder garde ta place quand tu quittes l’app' },
        { kind: 'fix', text: '9 corrections, dont le plantage au retour de Twitch' },
      ],
      testFirst: 'le widget « Mes AREA » en 4×3',
      feedbackUrl: 'mailto:beta@area.example',
      leaveUrl: 'https://area.example/beta/quitter',
      highlight: 'Widgets Android redimensionnables et 9 corrections.',
    } satisfies BetaVersionProps,
  },
  content: (props: BetaVersionProps, _lang, text) => ({
    subject: fill(text.subject, { version: props.version }),
    preview: props.highlight ?? fill(text.preview, { version: props.version }),
    tone: 'info',
    icon: 'flask',
    footer: { kind: 'beta', leaveUrl: props.leaveUrl },
    body: (
      <>
        <MailTitle>{text.title}</MailTitle>
        <MailText lead>{rich(text.lead, { version: props.version })}</MailText>
        <MailList
          items={props.notes.map((note) => ({
            icon: note.kind === 'new' ? 'sparkles' : 'bug',
            word: text.kind[note.kind],
            text: note.text,
          }))}
        />
        <MailText>{fill(text.priority, { target: props.testFirst })}</MailText>
        <MailButton href={props.feedbackUrl} icon="message" variant="ghost">
          {text.button}
        </MailButton>
      </>
    ),
  }),
});
