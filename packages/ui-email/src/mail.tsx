import type { ReactNode } from 'react';
import { render } from 'react-email';
import type { Tone } from './components/Drop.tsx';
import type { IconName } from './components/icons.ts';
import { type FooterSpec, MailLayout } from './components/MailLayout.tsx';
import type { Lang } from './lang.ts';
import { locales, type Messages } from './locales/index.ts';

/** The address an email is sent from; the server maps it to a real mailbox. */
export type Sender = 'hello' | 'support' | 'summary' | 'beta' | 'backoffice';

/** Properties every email needs. */
export interface BrandProps {
  /** Postal address shown in the footer. */
  address: string;
  /** Where the web client is served, such as "https://area.example": the logo comes from there. */
  assetsUrl: string;
  /** Where the poster font file is served; optional. */
  posterFontUrl?: string;
}

/** Where and when an account was used. The values are written in the account's language. */
export interface SessionFacts {
  /** Date, time and time zone. */
  when: string;
  device: string;
  ip: string;
  /** Deduced from the IP address: always shown as approximate. */
  place: string;
}

/** What one email says, once its properties are known. */
export interface MailContent {
  subject: string;
  preview: string;
  tone: Tone;
  icon: IconName;
  footer: FooterSpec;
  body: ReactNode;
}

interface MailDefinition<Id extends keyof Messages, P extends BrandProps> {
  id: Id;
  sender: Sender;
  /** Example properties, for the preview, the export and the tests. */
  samples: Record<Lang, P>;
  content: (props: P, lang: Lang, text: Messages[Id]) => MailContent;
}

/** An email: a React component, with what is needed to send it. */
export interface MailTemplate<P extends BrandProps> {
  (props: P & { lang?: Lang }): ReactNode;
  id: keyof Messages;
  sender: Sender;
  samples: Record<Lang, P>;
  content: (props: P, lang: Lang) => MailContent;
  PreviewProps: P & { lang: Lang };
}

const HEADER_MAX = 200;

// Line breaks and control characters must not reach a mail header, and bidirectional controls
// could make a subject read differently from what it holds. A long name cannot make it endless.
function headerSafe(value: string): string {
  const characters = Array.from(
    value
      .replace(/[\u200E\u200F\u202A-\u202E\u2066-\u2069]/g, '')
      .replace(/[\p{Cc}\u2028\u2029]+/gu, ' '),
  );
  return characters.length > HEADER_MAX
    ? `${characters.slice(0, HEADER_MAX - 1).join('')}…`
    : characters.join('');
}

// What the preview shows; scripts/preview.ts chooses the language and serves the logo and the font.
function previewProps<P extends BrandProps>(samples: Record<Lang, P>): P & { lang: Lang } {
  const env = globalThis.process?.env ?? {};
  const lang = env.AREA_PREVIEW_LANG === 'fr' ? 'fr' : 'en';
  const assetsUrl = env.AREA_PREVIEW_ASSETS ?? samples[lang].assetsUrl;
  const font = env.AREA_PREVIEW_FONT;
  return { ...samples[lang], assetsUrl, lang, ...(font !== undefined && { posterFontUrl: font }) };
}

/** Builds a template from what an email says. */
export function defineMail<Id extends keyof Messages, P extends BrandProps>({
  id,
  sender,
  samples,
  content: build,
}: MailDefinition<Id, P>): MailTemplate<P> {
  const content = (props: P, lang: Lang): MailContent => {
    const built = build(props, lang, locales[lang][id]);
    return { ...built, subject: headerSafe(built.subject), preview: headerSafe(built.preview) };
  };
  const template = ({ lang = 'en', ...props }: P & { lang?: Lang }) => {
    const { body, ...head } = content(props as unknown as P, lang);
    return (
      <MailLayout
        {...head}
        lang={lang}
        address={props.address}
        assetsUrl={props.assetsUrl}
        posterFontUrl={props.posterFontUrl}
      >
        {body}
      </MailLayout>
    );
  };
  return Object.assign(template, {
    id,
    sender,
    samples,
    content,
    PreviewProps: previewProps(samples),
  });
}

// Outlook for Windows ignores max-width: a table that only it reads holds the card at 600px.
const outlookTable = (html: string) =>
  html
    .replace(
      '<span data-mso="open"></span>',
      '<!--[if mso]><table role="presentation" width="600" align="center" cellpadding="0" cellspacing="0"><tr><td><![endif]-->',
    )
    .replace('<span data-mso="close"></span>', '<!--[if mso]></td></tr></table><![endif]-->');

/** An email ready to hand to a mail server. */
export interface RenderedMail {
  sender: Sender;
  subject: string;
  preview: string;
  html: string;
  text: string;
}

/** Renders an email in one language: subject, HTML and its plain text double. */
export async function renderMail<P extends BrandProps>(
  Template: MailTemplate<P>,
  props: P,
  lang: Lang,
): Promise<RenderedMail> {
  const { subject, preview } = Template.content(props, lang);
  const element = <Template {...props} lang={lang} />;
  const [html, text] = await Promise.all([
    render(element),
    render(element, {
      plainText: true,
      htmlToTextOptions: {
        wordwrap: false,
        selectors: [
          { selector: 'h1', options: { uppercase: false } },
          { selector: 'img', format: 'skip' },
          {
            selector: 'table.a-data',
            format: 'dataTable',
            options: { uppercaseHeaderCells: false },
          },
        ],
      },
    }),
  ]);
  return { sender: Template.sender, subject, preview, html: outlookTable(html), text };
}
