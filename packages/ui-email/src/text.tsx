import { Fragment, type ReactNode } from 'react';
import { Link } from 'react-email';
import { colors } from './theme.ts';
import { safeUrl } from './url.ts';

/** Values put in the `{name}` places of a translated string. */
export type Values = Readonly<Record<string, string | number>>;

/** Fills the `{name}` places in one pass: a value that holds braces stays as it is. */
function substitute(template: string, values: Values): string {
  return template.replace(/\{(\w+)\}/g, (_, name: string) => {
    const value = values[name];
    if (value === undefined) throw new Error(`Missing value for {${name}}`);
    return String(value);
  });
}

/** A translated string as plain text, without its bold and link marks. */
export function fill(template: string, values: Values = {}): string {
  return substitute(template.replace(/\*\*|\[|\]/g, ''), values);
}

/**
 * A translated string as React nodes: `**bold**` and `[link]`. The marks are read in the
 * translation only, before the values are filled, so user data can never add bold or a link.
 */
export function rich(template: string, values: Values = {}, href?: string): ReactNode {
  return template.split(/(\*\*[^*]+\*\*|\[[^\]]+\])/).map((part, index) => {
    // The parts never move: their position is their identity.
    const key = `${index}`;
    if (part.startsWith('**')) {
      // Bold is always in the ink colour, also inside the muted text of a note.
      return (
        <strong key={key} className="a-ink" style={{ color: colors.ink }}>
          {substitute(part.slice(2, -2), values)}
        </strong>
      );
    }
    if (part.startsWith('[')) {
      if (href === undefined) throw new Error('A link needs an address');
      return (
        <Link
          key={key}
          href={safeUrl(href)}
          style={{ color: 'inherit', textDecoration: 'underline' }}
        >
          {substitute(part.slice(1, -1), values)}
        </Link>
      );
    }
    return <Fragment key={key}>{substitute(part, values)}</Fragment>;
  });
}
