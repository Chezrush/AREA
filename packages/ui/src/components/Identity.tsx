import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';

/** Props of {@link Identity}. */
export interface IdentityProps {
  /** An Avatar or a ServiceDrop. */
  leading?: ReactNode;
  name: string;
  /** Such as the e-mail address. */
  detail?: string;
  /** Where the page of this person or thing is: the name is then a link. */
  href?: string;
}

/** Who or what a row is about, with its picture, such as in the first cell of a DataTable,
 * with a picture or a second line such as the key of a flag. */
export function Identity({ leading, name, detail, href }: IdentityProps) {
  return (
    <span className="inline-flex min-w-0 items-center gap-[10px] text-left">
      {leading}
      <span className="flex min-w-0 flex-col [overflow-wrap:anywhere]">
        {href === undefined ? (
          <span className="type-body-strong">{name}</span>
        ) : (
          <Link href={href} className="type-body-strong no-underline hover:underline">
            {name}
          </Link>
        )}
        {detail !== undefined && <span className="type-caption text-ink-2">{detail}</span>}
      </span>
    </span>
  );
}
