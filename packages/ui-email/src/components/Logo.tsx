import { MailWord } from './MailWord.tsx';

/** The strokes of the AREA logo of the design boards, on a 150.5 by 46 grid. */
const LOGO =
  'M4 42L20 12.5M30.5 4V42M46.5 42V4H59A10.75 10.75 0 0 1 59 25.5H46.5M58.5 25.5L69.5 42M105.5 4H85.5V42H105.5M85.5 23H102.5M120 42L136 12.5M146.5 4V42';

/**
 * The logo, drawn inline. Clients that drop SVG (Gmail, Outlook) show the word AREA instead,
 * which screen readers read in every client.
 */
export function MailLogo() {
  return (
    <>
      <svg
        className="a-mark"
        width="72"
        height="22"
        viewBox="0 0 150.5 46"
        fill="none"
        stroke="currentColor"
        strokeWidth="8"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
        focusable="false"
        style={{ display: 'block' }}
      >
        <path d={LOGO} />
      </svg>
      <MailWord>AREA</MailWord>
    </>
  );
}
